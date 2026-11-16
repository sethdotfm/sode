package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"time"

	"github.com/sethdotfm/sode/internal/swp08"
)

// Protect and connect layouts are hypotheses from the task; Phase 1 showed 0x8B is
// matrix, level, details, dstHi, dstLo, devHi, devLo on the Ultrix.
const (
	cmdExtProtectConnect    = 0x8C
	cmdExtProtectDisconnect = 0x8E
	cmdProtectConnect       = 0x0C
	cmdProtectDisconnect    = 0x0E
)

var phase2 = map[byte]bool{
	swp08.CmdExtProtectDumpReq:  true,
	swp08.CmdExtInterrogate:     true,
	cmdExtProtectInterrogate:    true,
	cmdProtectDeviceNameRequest: true,
	cmdExtProtectConnect:        true,
	cmdExtProtectDisconnect:     true,
	swp08.CmdExtConnect:         true,
	cmdProtectConnect:           true,
	cmdProtectDisconnect:        true,
}

type event struct {
	Link string  `json:"link"`
	Ms   float64 `json:"ms"` // from the step's send
	Hex  string  `json:"hex"`
}

type step struct {
	Name  string  `json:"name"`
	By    string  `json:"by"`
	Sent  string  `json:"sent"`
	AckMs float64 `json:"ackMs"`
	Seen  []event `json:"seen"`
	Note  string  `json:"note,omitempty"`
}

type p2 struct {
	extraDevs map[int]bool // devices Seth used for a step; the probe may clear only these and PROBE_DEV
	o       opts
	lg      *logger
	base    *results
	spare   int
	allowed map[int]bool
	steps   []step
	notes   []string
}

func (p *p2) note(format string, a ...any) {
	s := fmt.Sprintf(format, a...)
	p.notes = append(p.notes, s)
	p.lg.say("  %s", s)
}

// guard refuses a write outside the four allowed destinations or with a device the probe does not own.
func (p *p2) guard(m []byte) error {
	switch m[0] {
	case swp08.CmdExtConnect, cmdExtProtectConnect, cmdExtProtectDisconnect:
		if len(m) < 7 {
			return fmt.Errorf("short message %s", hexs(m))
		}
		dst, dev := int(m[3])<<8|int(m[4]), int(m[5])<<8|int(m[6])
		if !p.allowed[dst] {
			return fmt.Errorf("dst %d is not one of the allowed destinations", dst)
		}
		if m[0] == cmdExtProtectConnect && dev != p.o.probeDev {
			return fmt.Errorf("protect with device %d, only %d allowed", dev, p.o.probeDev)
		}
		if m[0] == cmdExtProtectDisconnect && dev != p.o.probeDev && dev != p.o.probeDev+1 && !p.extraDevs[dev] {
			return fmt.Errorf("unprotect with device %d", dev)
		}
	case cmdProtectConnect, cmdProtectDisconnect:
		// Multiplier byte must be 0, so dst and device are the plain bytes 3 and 4.
		if len(m) < 5 || m[2] != 0 || !p.allowed[int(m[3])] || int(m[4]) != p.o.probeDev {
			return fmt.Errorf("standard protect message %s not allowed", hexs(m))
		}
	}
	return nil
}

func (p *p2) dial(name string) (*link, error) {
	l, err := dial(name, p.o.addr, p.lg, phase2)
	if err != nil {
		return nil, fmt.Errorf("%w: dial %s: %v", errStop, name, err)
	}
	l.guard = p.guard
	return l, nil
}

func drain(ls ...*link) {
	for _, l := range ls {
		for len(l.rx) > 0 {
			<-l.rx
		}
	}
}

// gather waits, then returns everything each link received since the drain before the send.
func gather(at time.Time, wait time.Duration, ls ...*link) []event {
	time.Sleep(wait)
	var ev []event
	for _, l := range ls {
		for len(l.rx) > 0 {
			m := <-l.rx
			ev = append(ev, event{Link: l.name, Ms: ms(m.at.Sub(at)), Hex: hexs(m.msg)})
		}
	}
	return ev
}

// do sends one message from `by` and records what every listed link got in the next 1.5 s.
func (p *p2) do(name string, by *link, msg []byte, ls ...*link) (step, error) {
	drain(ls...)
	at, err := by.send(msg)
	s := step{Name: name, By: by.name, Sent: hexs(msg)}
	if err != nil {
		s.Note = err.Error()
		p.steps = append(p.steps, s)
		return s, err
	}
	s.AckMs = ms(time.Since(at)) // upper bound; the log has the exact ACK time
	s.Seen = gather(at, 1500*time.Millisecond, ls...)
	p.steps = append(p.steps, s)
	p.lg.say("%s: sent %s", name, s.Sent)
	for _, e := range s.Seen {
		p.lg.say("    %s +%.1f ms: %s", e.Link, e.Ms, e.Hex)
	}
	if len(s.Seen) == 0 {
		p.lg.say("    nothing back in 1.5 s")
	}
	return s, nil
}

func (p *p2) dump(l *link) (map[int][]protectEntry, error) {
	out := map[int][]protectEntry{}
	for lv := 0; lv < p.o.levels; lv++ {
		if _, err := l.send(swp08.ExtProtectDumpReq(p.o.matrix, lv, 0)); err != nil {
			return out, err
		}
		got, err := l.collect(func(m []byte) bool {
			return m[0] == swp08.CmdExtProtectDump && len(m) >= 3 && int(m[2]) == lv
		}, func(g []rxMsg) bool {
			n := 0
			for _, m := range g {
				n += int(m.msg[3])
			}
			return n >= p.base.DstCount
		}, time.Second, 15*time.Second)
		if err != nil {
			return out, err
		}
		n := 0
		for _, m := range got {
			d := m.msg[1:]
			count, first := int(d[2]), int(d[3])<<8|int(d[4])
			n += count
			for i := 0; i < count && 6+i*2 < len(d); i++ {
				hi, lo := d[5+i*2], d[6+i*2]
				if hi != 0 || lo != 0 {
					out[lv] = append(out[lv], protectEntry{Dst: first + i, Raw: hexs([]byte{hi, lo}), State: int(hi >> 4 & 3), Device: int(hi&0x0F)<<8 | int(lo)})
				}
			}
		}
		if n < p.base.DstCount {
			return out, fmt.Errorf("%w: level %d dump has %d of %d entries", errStop, lv, n, p.base.DstCount)
		}
	}
	return out, nil
}

func levelsWith(d map[int][]protectEntry, dst, dev int) []int {
	var lv []int
	for l := 0; l < 64; l++ {
		for _, e := range d[l] {
			if e.Dst == dst && e.Device == dev {
				lv = append(lv, l)
			}
		}
	}
	return lv
}

func (p *p2) interrogate(l *link, lv, dst int) (int, error) {
	drain(l)
	if _, err := l.send(swp08.ExtInterrogate(p.o.matrix, lv, dst)); err != nil {
		return -1, err
	}
	got, err := l.collect(func(m []byte) bool {
		return m[0] == swp08.CmdExtTally && len(m) >= 7 && int(m[2]) == lv && int(m[3])<<8|int(m[4]) == dst
	}, func([]rxMsg) bool { return true }, time.Second, time.Second)
	if err != nil || len(got) == 0 {
		return -1, err
	}
	m := got[0].msg
	return int(m[5])<<8 | int(m[6]), nil
}

func extProtect(cmd byte, matrix, lv, dst, dev int) []byte {
	return []byte{cmd, byte(matrix), byte(lv), byte(dst >> 8), byte(dst), byte(dev >> 8), byte(dev)}
}

func runPhase2(o opts, phase, basePath string, std bool) {
	f, err := os.OpenFile(filepath.Join(o.out, "phase"+phase+"-"+time.Now().Format("150405")+"-hex.log"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	lg := &logger{f: f, t0: time.Now()}
	b, err := os.ReadFile(basePath)
	if err != nil {
		fail(lg, fmt.Errorf("need -baseline: %v", err))
	}
	base := &results{}
	if err := json.Unmarshal(b, base); err != nil || base.DstCount == 0 {
		fail(lg, fmt.Errorf("bad baseline: %v", err))
	}
	p := &p2{o: o, lg: lg, base: base, allowed: map[int]bool{}, extraDevs: map[int]bool{}}
	for _, name := range o.dsts {
		d, ok := base.Allowed[name]
		if !ok {
			fail(lg, fmt.Errorf("%q not in baseline", name))
		}
		p.allowed[d] = true
	}
	p.spare = base.Allowed[o.dsts[0]]
	if !base.ProbeDevFree {
		fail(lg, fmt.Errorf("baseline says device %d is in use", o.probeDev))
	}
	lg.say("phase %s against %s, SPARE_DST %q = wire %d, PROBE_DEV %d", phase, o.addr, o.dsts[0], p.spare, o.probeDev)

	switch phase {
	case "2a":
		err = p.run2a()
	case "2b":
		err = p.run2b(std)
	case "live":
		err = p.runLive()
	case "cleanup":
	default:
		fail(lg, fmt.Errorf("unknown phase %q", phase))
	}
	keep := (phase == "2a" || phase == "live") && err == nil
	if err != nil {
		lg.say("STOPPED: %v", err)
	}
	var cerr error
	if !keep {
		cerr = p.cleanup()
	} else {
		lg.say("no cleanup on exit (phase %s); run -phase cleanup if anything is left", phase)
	}
	out, _ := json.MarshalIndent(map[string]any{"steps": p.steps, "notes": p.notes, "error": fmt.Sprint(err), "cleanupError": fmt.Sprint(cerr)}, "", "  ")
	_ = os.WriteFile(filepath.Join(o.out, "phase"+phase+"-"+lg.t0.Format("150405")+"-results.json"), out, 0o644)
	if err != nil || cerr != nil {
		os.Exit(1)
	}
}

// run2a is steps 1-5. On success it leaves the protect set for step 6.
func (p *p2) run2a() error {
	a, err := p.dial("A")
	if err != nil {
		return err
	}
	b, err := p.dial("B")
	if err != nil {
		a.close()
		return err
	}
	defer b.close()
	time.Sleep(300 * time.Millisecond)
	m, dst, dev := p.o.matrix, p.spare, p.o.probeDev

	p.lg.say("step 1: A protects wire %d level 0 with device %d", dst, dev)
	if _, err := p.do("1 protect", a, extProtect(cmdExtProtectConnect, m, 0, dst, dev), a, b); err != nil {
		a.close()
		return err
	}
	if _, err := p.do("1 check 0x8A", a, []byte{cmdExtProtectInterrogate, byte(m), 0, byte(dst >> 8), byte(dst)}, a, b); err != nil {
		a.close()
		return err
	}
	if _, err := p.do("1 device name", a, []byte{cmdProtectDeviceNameRequest, byte(dev >> 7), byte(dev & 0x7F)}, a, b); err != nil {
		a.close()
		return err
	}

	p.lg.say("step 2: dump all levels")
	d, err := p.dump(a)
	if err != nil {
		a.close()
		return err
	}
	lv := levelsWith(d, dst, dev)
	p.note("step 2: device %d protects wire %d on levels %v", dev, dst, lv)
	// PROBE_SIM_GO=1 runs the later steps on swp08sim, which has no protects.
	if len(lv) == 0 && os.Getenv("PROBE_SIM_GO") != "1" {
		a.close()
		return fmt.Errorf("%w: the protect did not take; nothing to test", errStop)
	}

	src := p.base.Sources[p.o.dsts[0]][0]
	alt := p.base.Sources[p.o.dsts[1]][0]
	if alt == src || alt < 0 {
		alt = src + 1
	}
	for _, who := range []*link{a, b} {
		p.lg.say("step 3: %s connects wire %d level 0 to src %d (now %d)", who.name, dst, alt, src)
		if _, err := p.do("3 connect by "+who.name, who, swp08.ExtConnect(m, 0, dst, alt), a, b); err != nil {
			a.close()
			return err
		}
		now, err := p.interrogate(who, 0, dst)
		if err != nil {
			a.close()
			return err
		}
		p.note("step 3: after %s's connect, wire %d level 0 is on src %d", who.name, dst, now)
		if now == alt {
			if _, err := p.do("3 restore by "+who.name, who, swp08.ExtConnect(m, 0, dst, src), a, b); err != nil {
				a.close()
				return err
			}
			back, err := p.interrogate(who, 0, dst)
			if err != nil {
				a.close()
				return err
			}
			p.note("step 3: restore by %s: src %d", who.name, back)
		}
	}

	p.lg.say("step 4: B unprotects with device %d", dev+1)
	if _, err := p.do("4 unprotect wrong device by B", b, extProtect(cmdExtProtectDisconnect, m, 0, dst, dev+1), a, b); err != nil {
		a.close()
		return err
	}
	if _, err := p.do("4 check 0x8A", a, []byte{cmdExtProtectInterrogate, byte(m), 0, byte(dst >> 8), byte(dst)}, a, b); err != nil {
		a.close()
		return err
	}
	d, err = p.dump(a)
	if err != nil {
		a.close()
		return err
	}
	lv4 := levelsWith(d, dst, dev)
	p.note("step 4: after B's unprotect with device %d, device %d protects levels %v", dev+1, dev, lv4)
	if !reflect.DeepEqual(lv4, lv) {
		p.note("step 4: B's wrong-device unprotect changed the protect; A sets it again for step 5")
		if _, err := p.do("4 re-protect", a, extProtect(cmdExtProtectConnect, m, 0, dst, dev), a, b); err != nil {
			a.close()
			return err
		}
	}

	p.lg.say("step 5: close A, open A2, dump")
	drain(b)
	closed := time.Now()
	a.close()
	time.Sleep(time.Second)
	for _, e := range gather(closed, 0, b) {
		p.note("step 5: B got %s %.1f ms after A closed", e.Hex, e.Ms)
	}
	a2, err := p.dial("A2")
	if err != nil {
		return err
	}
	defer a2.close()
	time.Sleep(300 * time.Millisecond)
	d, err = p.dump(a2)
	if err != nil {
		return err
	}
	p.note("step 5: after A closed, device %d protects wire %d on levels %v", dev, dst, levelsWith(d, dst, dev))
	if _, err := p.do("5 check 0x8A", a2, []byte{cmdExtProtectInterrogate, byte(m), 0, byte(dst >> 8), byte(dst)}, a2, b); err != nil {
		return err
	}
	return nil
}

// run2b is steps 7 and 8. Cleanup runs after it in every case.
func (p *p2) run2b(std bool) error {
	a, err := p.dial("A")
	if err != nil {
		return err
	}
	defer a.close()
	b, err := p.dial("B")
	if err != nil {
		return err
	}
	defer b.close()
	time.Sleep(300 * time.Millisecond)
	m, dst, dev := p.o.matrix, p.spare, p.o.probeDev

	d, err := p.dump(a)
	if err != nil {
		return err
	}
	lv := levelsWith(d, dst, dev)
	p.note("step 7: before, device %d protects wire %d on levels %v", dev, dst, lv)

	p.lg.say("step 7: A unprotects level 0 with device %d", dev)
	if _, err := p.do("7 unprotect", a, extProtect(cmdExtProtectDisconnect, m, 0, dst, dev), a, b); err != nil {
		return err
	}
	if d, err = p.dump(a); err != nil {
		return err
	}
	left := levelsWith(d, dst, dev)
	p.note("step 7: after one 0x8E on level 0, device %d protects levels %v", dev, left)
	for _, l := range left {
		if _, err := p.do(fmt.Sprintf("7 unprotect level %d", l), a, extProtect(cmdExtProtectDisconnect, m, l, dst, dev), a, b); err != nil {
			return err
		}
	}
	if len(left) > 0 {
		if d, err = p.dump(a); err != nil {
			return err
		}
		if l := levelsWith(d, dst, dev); len(l) > 0 {
			return fmt.Errorf("%w: protect will not clear on levels %v", errStop, l)
		}
	}

	if std {
		p.lg.say("step 8: standard 0x0C / 0x0E")
		if _, err := p.do("8 std protect", a, []byte{cmdProtectConnect, byte(m << 4), 0, byte(dst), byte(dev)}, a, b); err != nil {
			return err
		}
		if d, err = p.dump(a); err != nil {
			return err
		}
		p.note("step 8: after 0x0C, device %d protects levels %v", dev, levelsWith(d, dst, dev))
		if _, err := p.do("8 std unprotect", a, []byte{cmdProtectDisconnect, byte(m << 4), 0, byte(dst), byte(dev)}, a, b); err != nil {
			return err
		}
		if d, err = p.dump(a); err != nil {
			return err
		}
		p.note("step 8: after 0x0E, device %d protects levels %v", dev, levelsWith(d, dst, dev))
	}
	return nil
}

// cleanup clears every protect PROBE_DEV holds on the allowed destinations, restores
// their sources and compares the protect dump with the Phase 1 baseline.
func (p *p2) cleanup() error {
	p.lg.say("cleanup")
	c, err := p.dial("C")
	if err != nil {
		p.lg.say("CLEANUP FAILED, cannot connect: %v. Check UDX 01-04 in DashBoard for device %d protects.", err, p.o.probeDev)
		return err
	}
	defer c.close()
	time.Sleep(300 * time.Millisecond)
	d, err := p.dump(c)
	if err != nil {
		return p.cleanFail(err)
	}
	// Only PROBE_DEV: the probe never sets a protect with any other device.
	for dst := range p.allowed {
		devs := []int{p.o.probeDev}
		for dv := range p.extraDevs {
			devs = append(devs, dv)
		}
		for _, dv := range devs {
			for _, l := range levelsWith(d, dst, dv) {
				if _, err := p.do(fmt.Sprintf("cleanup unprotect dst %d level %d device %d", dst, l, dv), c, extProtect(cmdExtProtectDisconnect, p.o.matrix, l, dst, dv), c); err != nil {
					return p.cleanFail(err)
				}
			}
		}
	}
	for _, name := range p.o.dsts {
		dst := p.base.Allowed[name]
		for lv := 0; lv < p.o.levels; lv++ {
			want := p.base.Sources[name][lv]
			if want < 0 {
				continue
			}
			now, err := p.interrogate(c, lv, dst)
			if err != nil {
				return p.cleanFail(err)
			}
			if now == want {
				continue
			}
			p.note("cleanup: %q level %d is on src %d, restoring %d", name, lv, now, want)
			if _, err := p.do("cleanup restore", c, swp08.ExtConnect(p.o.matrix, lv, dst, want), c); err != nil {
				return p.cleanFail(err)
			}
			if now, err = p.interrogate(c, lv, dst); err != nil || now != want {
				return p.cleanFail(fmt.Errorf("%q level %d still on src %d after restore (%v)", name, lv, now, err))
			}
		}
	}
	d, err = p.dump(c)
	if err != nil {
		return p.cleanFail(err)
	}
	if !reflect.DeepEqual(d, p.base.Baseline) {
		got, _ := json.Marshal(d)
		return p.cleanFail(fmt.Errorf("protect dump differs from the baseline: %s", got))
	}
	p.note("cleanup: protect dump matches the Phase 1 baseline; sources on the allowed destinations match")
	return nil
}

func (p *p2) cleanFail(err error) error {
	p.lg.say("CLEANUP FAILED: %v. A protect or route may be left on UDX 01-04; check them in DashBoard (device %d).", err, p.o.probeDev)
	return errors.Join(errStop, err)
}
