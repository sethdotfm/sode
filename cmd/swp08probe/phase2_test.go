package main

import (
	"testing"

	"github.com/sethdotfm/sode/internal/swp08"
)

func TestGuard(t *testing.T) {
	p := &p2{o: opts{probeDev: 126}, allowed: map[int]bool{26: true, 27: true, 28: true, 29: true}}
	ok := [][]byte{
		extProtect(cmdExtProtectConnect, 0, 0, 26, 126),
		extProtect(cmdExtProtectDisconnect, 0, 0, 26, 127),
		swp08.ExtConnect(0, 0, 29, 99),
		{cmdProtectConnect, 0, 0, 26, 126},
		swp08.ExtProtectDumpReq(0, 0, 0),
	}
	bad := [][]byte{
		extProtect(cmdExtProtectConnect, 0, 0, 64, 126),
		extProtect(cmdExtProtectConnect, 0, 0, 26, 9),
		extProtect(cmdExtProtectDisconnect, 0, 0, 64, 9),
		extProtect(cmdExtProtectDisconnect, 0, 0, 26, 9),
		swp08.ExtConnect(0, 0, 30, 99),
		swp08.ExtConnect(0, 0, 26+256, 99),
		{cmdProtectConnect, 0, 1, 26, 126},
		{cmdProtectDisconnect, 0, 0, 64, 126},
	}
	for _, m := range ok {
		if err := p.guard(m); err != nil {
			t.Errorf("%s refused: %v", hexs(m), err)
		}
	}
	for _, m := range bad {
		if p.guard(m) == nil {
			t.Errorf("%s allowed", hexs(m))
		}
	}
	if phase2[swp08.CmdGoSalvo] || phase2[0x78] || phase1[swp08.CmdExtConnect] || phase1[cmdExtProtectConnect] {
		t.Error("allowlist lets a salvo, or a write in phase 1")
	}
}
