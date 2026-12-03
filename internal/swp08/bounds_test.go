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

// The 7-byte form's details byte is a kind of 0 to 3. Other bits are not a kind.
func TestParseProtectChangeMasksKind(t *testing.T) {
	ev, err := Parse([]byte{CmdExtProtectTally, 0x00, 0x00, 0x80, 0x00, 0x05, 0x00, 0x03})
	if err != nil {
		t.Fatal(err)
	}
	if p := ev.Protects[0]; p.Kind > 3 {
		t.Errorf("Kind %d", p.Kind)
	}
}
