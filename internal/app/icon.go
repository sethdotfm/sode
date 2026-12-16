package app

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"net/http"
	"slices"
	"strconv"
	"sync"
)

// App icon: Lucide "route" glyph on a solid dark tile, in the kit's dark accent (--bl-accent of
// web/vendor/belay-ui/css/bl.tokens.css). TestIconAccentIsTheKitAccent keeps the two in step.
var (
	iconDark   = color.NRGBA{0x08, 0x08, 0x08, 0xff}
	iconAccent = color.NRGBA{0x45, 0xbd, 0xf0, 0xff}
	iconSizes  = []int{180, 192, 512}
)

var iconCache sync.Map // size → []byte

// Glyph in 24-unit space, stroke 2. It mirrors Lucide "route" (M9 19h8.5a3.5 3.5 0 0 0
// 0-7h-11a3.5 3.5 0 0 1 0-7H15 plus circles at (6,19) and (18,5), r=3). Drawn at 56% of
// the tile, inside the maskable safe zone.
type seg struct{ x1, y1, x2, y2 float64 }

var iconLines = []seg{{9, 19, 17.5, 19}, {17.5, 12, 6.5, 12}, {6.5, 5, 15, 5}}

func inGlyph(x, y float64) bool {
	for _, l := range iconLines {
		if distSeg(x, y, l) <= 1 {
			return true
		}
	}
	if distArc(x, y, 17.5, 15.5, 3.5, true) <= 1 || distArc(x, y, 6.5, 8.5, 3.5, false) <= 1 {
		return true
	}
	for _, c := range [][2]float64{{6, 19}, {18, 5}} {
		if math.Abs(math.Hypot(x-c[0], y-c[1])-3) <= 1 {
			return true
		}
	}
	return false
}

func distSeg(x, y float64, s seg) float64 {
	dx, dy := s.x2-s.x1, s.y2-s.y1
	t := math.Max(0, math.Min(1, ((x-s.x1)*dx+(y-s.y1)*dy)/(dx*dx+dy*dy)))
	return math.Hypot(x-(s.x1+t*dx), y-(s.y1+t*dy))
}

func distArc(x, y, cx, cy, r float64, right bool) float64 {
	if dx := x - cx; (dx >= 0) == right {
		return math.Abs(math.Hypot(dx, y-cy) - r)
	}
	return math.Min(math.Hypot(x-cx, y-(cy-r)), math.Hypot(x-cx, y-(cy+r)))
}

func iconURL(size int) string {
	return "icon.png?s=" + strconv.Itoa(size)
}

func renderIcon(size int) []byte {
	bg, fg := iconDark, iconAccent
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	scale := float64(size) * 12 / 512 // pixels per glyph unit
	off := (float64(size) - 24*scale) / 2
	const n = 3 // samples per axis, for smooth edges
	mix := func(a, b uint8, k float64) uint8 { return uint8(math.Round(float64(a)*(1-k) + float64(b)*k)) }
	for py := range size {
		for px := range size {
			hit := 0
			for sy := range n {
				for sx := range n {
					x := (float64(px) + (float64(sx)+0.5)/n - off) / scale
					y := (float64(py) + (float64(sy)+0.5)/n - off) / scale
					if inGlyph(x, y) {
						hit++
					}
				}
			}
			k := float64(hit) / (n * n)
			img.SetNRGBA(px, py, color.NRGBA{mix(bg.R, fg.R, k), mix(bg.G, fg.G, k), mix(bg.B, fg.B, k), 0xff})
		}
	}
	var buf bytes.Buffer
	png.Encode(&buf, img)
	return buf.Bytes()
}

func serveIcon(w http.ResponseWriter, r *http.Request) {
	size, _ := strconv.Atoi(r.URL.Query().Get("s"))
	if !slices.Contains(iconSizes, size) {
		size = 192
	}
	b, ok := iconCache.Load(size)
	if !ok {
		b, _ = iconCache.LoadOrStore(size, renderIcon(size))
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.Write(b.([]byte))
}
