package swp08

import (
	"bytes"
	"testing"
)

// The real Ultrix has about 720 destinations (docs/agents/router-verified.md), so the high byte of an extended number
// must reach the crosspoint. The wire bytes are written out by hand from the spec layout: cmd, matrix, level, dstH,
// dstL, srcH, srcL.
func TestParseExtNumbersOver255(t *testing.T) {
	cases := []struct {
		dst, src int
		wire     []byte // matrix, level, dstH, dstL, srcH, srcL
	}{
		{255, 256, []byte{0x00, 0x02, 0x00, 0xFF, 0x01, 0x00}},
		{256, 255, []byte{0x00, 0x02, 0x01, 0x00, 0x00, 0xFF}},
		{300, 720, []byte{0x00, 0x02, 0x01, 0x2C, 0x02, 0xD0}},
		{720, 300, []byte{0x00, 0x02, 0x02, 0xD0, 0x01, 0x2C}},
		{65535, 65535, []byte{0x00, 0x02, 0xFF, 0xFF, 0xFF, 0xFF}},
	}
	builders := []struct {
		cmd  byte
		make func(matrix, level, dst, src int) []byte
	}{
		{CmdExtConnected, ExtConnected},
		{CmdExtTally, ExtTally},
	}
	for _, b := range builders {
		for _, tc := range cases {
			lit := append([]byte{b.cmd}, tc.wire...)
			if got := b.make(0, 2, tc.dst, tc.src); !bytes.Equal(got, lit) {
				t.Errorf("cmd 0x%02X dst %d src %d: built % X, want % X", b.cmd, tc.dst, tc.src, got, lit)
			}
			want := Crosspoint{Matrix: 0, Level: 2, Dst: tc.dst, Src: tc.src, Cmd: b.cmd}
			ev, err := Parse(lit)
			if err != nil || len(ev.Crosspoints) != 1 || ev.Crosspoints[0] != want {
				t.Errorf("Parse(% X) = %+v, %v; want %+v", lit, ev.Crosspoints, err, want)
			}
			// The same bytes through the frame layer, as the client gets them from the router.
			fs := decodeAll(t, Encode(lit))
			if len(fs) != 1 || fs[0].Kind != KindMsg || fs[0].Err != nil {
				t.Fatalf("decode of % X: frames %+v", lit, fs)
			}
			if ev, err := Parse(fs[0].Msg); err != nil || len(ev.Crosspoints) != 1 || ev.Crosspoints[0] != want {
				t.Errorf("framed Parse(% X) = %+v, %v; want %+v", lit, ev.Crosspoints, err, want)
			}
		}
	}
}
