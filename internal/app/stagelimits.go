package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync/atomic"
	"time"
)

// Limits of an import or a restore of Settings, whose file can be very large (exportMaxUpload). An own import has its
// own, smaller ones (ownimport.go). Vars so tests can make them small.
var (
	// stageIdle: each stageStep of the file has this long to come. So a large file on a slow line has the time that it
	// needs, and a page that went away does not hold the slot.
	stageIdle       = time.Minute
	stageStep int64 = 1 << 20
	stageWait       = 5 * time.Second // the page checks again on each router change, so a second one waits a little
	// stageReserve stays free for the config, the stores and the logs, which share the volume.
	stageReserve int64 = 64 << 20
	stageFree          = freeSpace
)

const stageRoomEvery = 8 << 20 // bytes between two looks at the free space

var errStageBusy = &exportErr{http.StatusConflict, "busy", "Another import or restore still runs. Try again when it is done."}

func noRoom(need int64) error {
	return &exportErr{http.StatusInsufficientStorage, "no_space",
		fmt.Sprintf("The disk of Sode has too little free space for this file. It needs %d MiB. Make room, then try again.", (need+1<<20-1)>>20)}
}

// upload gives the stage of a large file: one at a time, with a time limit and only with room on the disk. The slot is
// free again when done runs.
func (a *App) upload(w http.ResponseWriter, r *http.Request) stageFunc {
	rc := http.NewResponseController(w)
	_ = rc.SetReadDeadline(time.Now().Add(stageIdle)) // for the plan; the recorder of a test has no deadline
	return func(body io.Reader) (_ *exportBundle, done func(), _ error) {
		none := func() {}
		free, ok := a.takeStage(r.Context())
		if !ok {
			return nil, none, errStageBusy
		}
		if err := a.stageHasRoom(r.ContentLength); err != nil {
			free()
			return nil, none, err
		}
		in := &steadyReader{r: body, more: func() { _ = rc.SetReadDeadline(time.Now().Add(stageIdle)) }}
		b, clean, err := a.stageImport(in)
		if errors.Is(err, os.ErrDeadlineExceeded) {
			err = &exportErr{http.StatusRequestTimeout, "timeout", "The upload stopped. Try again."}
		}
		if err == nil {
			_ = rc.SetReadDeadline(time.Time{}) // else it ends the request during the import
		}
		return b, func() { clean(); free() }, err
	}
}

var errUploadReplaced = &exportErr{http.StatusConflict, "upload_ended", "This upload ended, because a newer one started or another browser runs setup now."}

// uploadHold is one upload that can end before its last byte.
type uploadHold struct {
	r     io.Reader
	ended atomic.Bool
	wake  func() // ends a read that waits
}

func (h *uploadHold) end() {
	if h != nil {
		h.ended.Store(true)
		h.wake()
	}
}

func (h *uploadHold) Read(b []byte) (int, error) {
	if h.ended.Load() {
		return 0, errUploadReplaced
	}
	return h.r.Read(b)
}

// uploadNewest is upload for the restore in setup. Only the browser that runs setup has the key for it, so a newer one
// ends the one before it and gets the slot. A browser that no longer runs setup also loses its upload (setup.go).
func (a *App) uploadNewest(w http.ResponseWriter, r *http.Request) stageFunc {
	stage, rc := a.upload(w, r), http.NewResponseController(w)
	return func(body io.Reader) (*exportBundle, func(), error) {
		h := &uploadHold{r: body, wake: func() { _ = rc.SetReadDeadline(time.Now()) }}
		a.restoring.Swap(h).end()
		b, done, err := stage(h)
		a.restoring.CompareAndSwap(h, nil)
		if err != nil && h.ended.Load() {
			h.wake() // the stage can have set a new deadline after end, and the server still reads the rest of the body
			err = errUploadReplaced
		}
		return b, done, err
	}
}

func (a *App) takeStage(ctx context.Context) (free func(), ok bool) {
	ctx, cancel := context.WithTimeout(ctx, stageWait)
	defer cancel()
	select {
	case a.stageSlot <- struct{}{}:
		return func() { <-a.stageSlot }, true
	case <-ctx.Done():
		return nil, false
	}
}

// stageHasRoom: the zip and its files are on the disk together, and images take the same room in both. length is
// negative when the browser does not give it. roomReader then has to do.
func (a *App) stageHasRoom(length int64) error {
	need := 2*max(length, 0) + stageReserve
	if err := os.MkdirAll(a.stagesDir(), 0o700); err != nil {
		return err
	}
	if n, ok := stageFree(a.stagesDir()); ok && n < need {
		return noRoom(need)
	}
	return nil
}

// steadyReader calls more for each stageStep that came.
type steadyReader struct {
	r    io.Reader
	n    int64
	more func()
}

func (s *steadyReader) Read(b []byte) (int, error) {
	if s.n == 0 {
		s.more()
	}
	n, err := s.r.Read(b)
	if s.n += int64(n); s.n >= stageStep {
		s.n = 0
	}
	return n, err
}

// roomReader stops a copy to the staging directory dir when the next bytes would take the reserve.
type roomReader struct {
	r   io.Reader
	dir string
	n   int64
}

func (s *roomReader) Read(b []byte) (int, error) {
	if s.n <= 0 {
		s.n = stageRoomEvery
		if free, ok := stageFree(s.dir); ok && free < stageReserve {
			return 0, noRoom(stageReserve)
		}
	}
	n, err := s.r.Read(b)
	s.n -= int64(n)
	return n, err
}
