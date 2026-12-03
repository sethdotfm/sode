package swp08

import "testing"

// Run with go test ./internal/swp08 -fuzz FuzzDecodeParse. A plain go test runs only the seeds.
func FuzzDecodeParse(f *testing.F) {
	for _, m := range [][]byte{
		ExtConnected(0, 2, 300, 7),
		ExtTallyDump(0, 3, 1000, []int{5, 1500, 0xFFFF}),
		ExtTallyDump(0, 0, 65535, []int{1, 2, 3}),
		NamesResp(true, false, 0, 0, 2, 300, []string{"DSM5", "Zoom Return 1"}),
		NamesResp(false, true, 0, 0, 3, 0, []string{"CAM 1", "CAM 2"}),
		{CmdExtProtectDump, 0, 0, 2, 0, 0x40, 0x20, 0x09, 0, 0},
		{0x8D, 0, 0, 1, 0, 0x1A, 0, 0x7E},
		{CmdConnected, 0x12, 0x32, 0x05, 0x07},
	} {
		f.Add(Encode(m))
	}
	f.Add([]byte{DLE, STX, DLE, DLE, DLE, ETX, DLE, ACK, DLE, NAK, DLE, 0x00})
	f.Fuzz(func(t *testing.T, p []byte) {
		var whole, single Decoder
		var a, b []Frame
		whole.Feed(p, func(fr Frame) { a = append(a, fr) })
		for i := range p {
			single.Feed(p[i:i+1], func(fr Frame) { b = append(b, fr) })
			if len(single.buf) > maxMsg {
				t.Fatalf("buffer %d bytes past maxMsg %d", len(single.buf), maxMsg)
			}
		}
		if len(whole.buf) > maxMsg {
			t.Fatalf("buffer %d bytes past maxMsg %d", len(whole.buf), maxMsg)
		}
		if len(a) != len(b) {
			t.Fatalf("whole gave %d frames, one byte at a time %d", len(a), len(b))
		}
		for _, fr := range a {
			if fr.Kind != KindMsg {
				continue
			}
			ev, err := Parse(fr.Msg)
			for _, x := range ev.Crosspoints {
				if x.Dst < 0 || x.Dst > 0xFFFF || x.Src < 0 || x.Src > 0xFFFF {
					t.Fatalf("crosspoint %+v out of range (% X)", x, fr.Msg)
				}
			}
			for _, x := range ev.Protects {
				if x.Dst < 0 || x.Dst > 0xFFFF || x.Kind < 0 || x.Kind > 3 {
					t.Fatalf("protect %+v out of range (% X)", x, fr.Msg)
				}
			}
			if nb := ev.Names; nb != nil {
				if err != nil {
					t.Fatalf("names with error %v", err)
				}
				if nb.First+len(nb.Names) > 0x10000 {
					t.Fatalf("names %d+%d past 65535", nb.First, len(nb.Names))
				}
			}
		}
	})
}
