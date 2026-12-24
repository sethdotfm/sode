package app

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/sethdotfm/sode/internal/filestore"
)

// An export goes out as it is read, one image at a time, so its size does not matter to memory.

// zipFile is one entry. blob gives an image when the entry is written.
type zipFile struct {
	name string
	size int64
	data []byte
	blob func() ([]byte, bool)
}

type exportPlan struct {
	made  time.Time
	files []zipFile
	// leftOut names the owner of each image that is not in the file, since Sode cannot read it.
	leftOut []string
}

// exportNow dates an export. Tests fix it, since the deflated manifest's length moves with the time's digits. A
// size counted before an export can then differ from it by a byte.
var exportNow = time.Now

func (p *exportPlan) add(name string, data []byte) {
	p.files = append(p.files, zipFile{name: name, size: int64(len(data)), data: data})
}

// addImage adds the image that blobs holds as key. false: it has no image type, or Sode cannot read it. owner is for
// leftOut.
func (p *exportPlan) addImage(owner, name, typ string, blobs *filestore.BlobDir, key string) bool {
	ext := artExt[typ]
	n, ok := blobs.Size(key)
	if ext == "" || !ok || n == 0 {
		p.leftOut = append(p.leftOut, owner)
		return false
	}
	p.files = append(p.files, zipFile{name: name + "." + ext, size: n, blob: func() ([]byte, bool) { return blobs.Get(key) }})
	return true
}

const leftOutNames = 3 // the dialog has room for three lines

// leftOutText is "" when each image is in the file.
func (p *exportPlan) leftOutText() string {
	if len(p.leftOut) == 0 {
		return ""
	}
	names := slices.Compact(slices.Clone(p.leftOut))
	more := ""
	if n := len(names) - leftOutNames; n > 0 {
		names, more = names[:leftOutNames], fmt.Sprintf(" and %d more", n)
	}
	n := len(p.leftOut)
	return fmt.Sprintf("%d %s not in the file, since Sode cannot read %s: %s%s", n, plural(n, "image is", "images are"), plural(n, "it", "them"), strings.Join(names, ", "), more)
}

// fits refuses a file that the import would refuse (exportload.go).
func (p *exportPlan) fits() error {
	if len(p.files) > exportMaxEntries {
		return fmt.Errorf("the export holds over %d files: pick fewer items", exportMaxEntries)
	}
	var total, yaml int64
	for _, f := range p.files {
		if f.size > exportMaxEntry {
			return fmt.Errorf("%s is over %d MiB: pick fewer items", f.name, exportMaxEntry>>20)
		}
		total += f.size
		if f.blob == nil {
			yaml += f.size
		}
	}
	if total > exportMaxUpload || yaml > exportMaxTotal {
		return errors.New("the export is too large to import: pick fewer items")
	}
	return nil
}

var errExportChanged = errors.New("an image changed or went during the export: try again")

func (p *exportPlan) write(w io.Writer) error {
	return p.zip(w, func(zw io.Writer, f zipFile) error {
		b := f.data
		if f.blob != nil {
			var ok bool
			if b, ok = f.blob(); !ok || int64(len(b)) != f.size {
				return fmt.Errorf("%s: %w", f.name, errExportChanged)
			}
		}
		_, err := zw.Write(b)
		return err
	})
}

// size is the bytes that write gives. It reads no image: an image is stored, so only its length counts.
func (p *exportPlan) size() (int64, error) {
	var n byteCount
	blank := make([]byte, 64<<10)
	err := p.zip(&n, func(zw io.Writer, f zipFile) error {
		if f.blob == nil {
			_, err := zw.Write(f.data)
			return err
		}
		for left := f.size; left > 0; left -= int64(len(blank)) {
			if _, err := zw.Write(blank[:min(left, int64(len(blank)))]); err != nil {
				return err
			}
		}
		return nil
	})
	return int64(n), err
}

type byteCount int64

func (n *byteCount) Write(b []byte) (int, error) {
	*n += byteCount(len(b))
	return len(b), nil
}

// zip stores images and packs YAML. exportMaxTotal needs that: an image takes as much room in the zip as unpacked.
func (p *exportPlan) zip(w io.Writer, body func(io.Writer, zipFile) error) error {
	zw := zip.NewWriter(w)
	for _, f := range p.files {
		method := zip.Deflate
		if path.Ext(f.name) != ".yaml" {
			method = zip.Store
		}
		fw, err := zw.CreateHeader(&zip.FileHeader{Name: f.name, Method: method, Modified: p.made})
		if err != nil {
			return err
		}
		if err := body(fw, f); err != nil {
			return err
		}
	}
	return zw.Close()
}

// buildExport holds the whole file in memory: an own export has no image.
func (a *App) buildExport(req exportReq) ([]byte, error) {
	p, err := a.planExport(req)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	err = p.write(&buf)
	return buf.Bytes(), err
}
