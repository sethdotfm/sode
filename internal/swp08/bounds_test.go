package swp08

import (
	"bytes"
	"testing"
)

// A names block shorter than its length code says is cut off: Parse refuses it and gives no names.
func TestParseRefusesTruncatedNames(t *testing.T) {
	m := []byte{CmdExtSrcNames, 0, 0, 3, 0, 0, 4}
	m = append(m, bytes.Repeat([]byte("0123456789ABCDEF"), 4)...)
	ev, err := Parse(m[:len(m)-8])
	if err == nil {
		t.Fatalf("truncated names parsed: %+v", ev.Names)
	}
	if ev.Names != nil {
		t.Errorf("a refused block still gives names: %+v", ev.Names)
	}
	if _, err := Parse(m); err != nil {
		t.Fatalf("whole block: %v", err)
	}
}

func TestParseRefusesNumbersPast16Bits(t *testing.T) {
	for name, m := range map[string][]byte{
		"ext tally dump":   ExtTallyDump(0, 0, 65535, []int{1, 2, 3}),
		"ext protect dump": {CmdExtProtectDump, 0, 0, 2, 0xFF, 0xFF, 0x10, 0x01, 0x10, 0x01},
		"ext names":        NamesResp(false, true, 0, 0, 0, 65534, []string{"A", "B", "C"}),
	} {
		ev, err := Parse(m)
		if err == nil {
			t.Errorf("%s: parsed past 65535: %+v %+v %+v", name, ev.Crosspoints, ev.Protects, ev.Names)
		}
		if len(ev.Crosspoints) != 0 || len(ev.Protects) != 0 || ev.Names != nil {
			t.Errorf("%s: a refused message still gives data", name)
		}
	}
	if _, err := Parse(ExtTallyDump(0, 0, 65533, []int{1, 2, 3})); err != nil {
		t.Errorf("dump to 65535: %v", err)
	}
}

// A details byte outside 0 to 3 is still a Protect, held as a Router lock that Sode does not clear.
func TestParseProtectChangeBoundsKind(t *testing.T) {
	ev, err := Parse([]byte{CmdExtProtectTally, 0x00, 0x00, 0x80, 0x00, 0x05, 0x00, 0x03})
	if err != nil {
		t.Fatal(err)
	}
	if p := ev.Protects[0]; !p.Protected || p.Kind != KindRouterLock {
		t.Errorf("got %+v, want protected as a Router lock", p)
	}
}

// A names block whose length code does not fit still reads when the rest splits into a valid name length.
func TestParseNamesWithMismatchedLengthCode(t *testing.T) {
	m := []byte{CmdExtSrcNames, 0, 0, 3, 0, 0, 2}
	m = append(m, []byte("CAM 1   CAM 2   ")...) // code 3 says 16 chars, the router sent 8
	ev, err := Parse(m)
	if err != nil || ev.Names == nil || len(ev.Names.Names) != 2 || ev.Names.Names[1] != "CAM 2" {
		t.Fatalf("got %+v, %v", ev.Names, err)
	}
}
