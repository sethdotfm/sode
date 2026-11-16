package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/sethdotfm/sode/internal/swp08"
)

// runLive keeps sessions A and B open and runs one command per stdin line, so a
// person can work in DashBoard between steps. B only listens.
func (p *p2) runLive() error {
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
	lines := make(chan string)
	go func() {
		sc := bufio.NewScanner(os.Stdin)
		for sc.Scan() {
			lines <- sc.Text()
		}
		close(lines)
	}()
	p.lg.say("live: ready")
	// The router has no idle timeout that we know of; Sode's own client probes after 10 s idle, so do the same.
	tick := time.NewTicker(10 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-tick.C:
			for _, l := range []*link{a, b} {
				p.flush(a, b)
				if _, err := p.interrogate(l, 0, p.spare); err != nil {
					return err
				}
			}
		case line, ok := <-lines:
			if !ok {
				return nil
			}
			f := strings.Fields(line)
			if len(f) == 0 {
				continue
			}
			p.flush(a, b)
			p.lg.say("> %s", line)
			done, err := p.command(a, b, f)
			if err != nil {
				return err
			}
			if done {
				p.flush(a, b)
				return nil
			}
			p.lg.say("live: ready")
			tick.Reset(10 * time.Second)
		}
	}
}

// flush prints everything A and B got since the last command, so messages that DashBoard causes show up.
func (p *p2) flush(ls ...*link) {
	for _, l := range ls {
		for len(l.rx) > 0 {
			m := <-l.rx
			p.lg.say("  [%s %s] %s", l.name, m.at.Format("15:04:05.000"), hexs(m.msg))
		}
	}
}

func levelArgs(f []string, max int) ([]int, error) {
	if len(f) == 1 && f[0] == "all" {
		var lv []int
		for l := 0; l < max; l++ {
			lv = append(lv, l)
		}
		return lv, nil
	}
	var lv []int
	for _, s := range f {
		n, err := strconv.Atoi(s)
		if err != nil || n < 0 || n >= max {
			return nil, fmt.Errorf("bad level %q", s)
		}
		lv = append(lv, n)
	}
	if len(lv) == 0 {
		return nil, fmt.Errorf("no levels")
	}
	return lv, nil
}

// command returns done for quit. A bad command is reported and is not an error.
func (p *p2) command(a, b *link, f []string) (bool, error) {
	m, dst := p.o.matrix, p.spare
	// "@DST cmd ..." aims one command at another allowed wire destination.
	if strings.HasPrefix(f[0], "@") {
		d, err := strconv.Atoi(f[0][1:])
		if err != nil || !p.allowed[d] || len(f) < 2 {
			p.lg.say("  bad command: @DST must be an allowed wire destination")
			return false, nil
		}
		dst, f = d, f[1:]
	}
	bad := func(err error) (bool, error) { p.lg.say("  bad command: %v", err); return false, nil }
	switch f[0] {
	case "quit":
		return true, nil
	case "events":
	case "protect": // protect LEVELS|all, device PROBE_DEV, from A
		lv, err := levelArgs(f[1:], p.o.levels)
		if err != nil {
			return bad(err)
		}
		drain(a, b)
		start := time.Now()
		for _, l := range lv {
			if _, err := a.send(extProtect(cmdExtProtectConnect, m, l, dst, p.o.probeDev)); err != nil {
				return false, err
			}
		}
		ev := gather(start, 1500*time.Millisecond, a, b)
		last := 0.0
		for _, e := range ev {
			p.lg.say("    %s +%.1f ms: %s", e.Link, e.Ms, e.Hex)
			if e.Link == "A" && strings.HasPrefix(e.Hex, "8D") && e.Ms > last {
				last = e.Ms
			}
		}
		p.note("protect %v: %d sends; last 0x8D on A at +%.1f ms", lv, len(lv), last)
	case "unprotect": // unprotect DEV LEVELS|all, from A
		if len(f) < 3 {
			return bad(fmt.Errorf("unprotect DEV LEVELS"))
		}
		dev, err := strconv.Atoi(f[1])
		if err != nil {
			return bad(err)
		}
		if dev != p.o.probeDev && !p.extraDevs[dev] {
			return bad(fmt.Errorf("device %d is not PROBE_DEV and not allowed with allowdev", dev))
		}
		lv, err := levelArgs(f[2:], p.o.levels)
		if err != nil {
			return bad(err)
		}
		for _, l := range lv {
			if _, err := p.do(fmt.Sprintf("unprotect level %d device %d", l, dev), a, extProtect(cmdExtProtectDisconnect, m, l, dst, dev), a, b); err != nil {
				return false, err
			}
		}
	case "allowdev": // allowdev N: Seth said the probe may clear device N on the allowed destinations
		dev, err := strconv.Atoi(f[len(f)-1])
		if err != nil || dev == p.o.knownDev {
			return bad(fmt.Errorf("allowdev needs a device number that is not %d", p.o.knownDev))
		}
		p.extraDevs[dev] = true
		p.note("device %d may now be cleared on the allowed destinations", dev)
	case "stdprotect", "stdunprotect": // stdprotect LEVEL: 0x0C or 0x0E, device PROBE_DEV, from A; numbers below 128 only
		l, err := strconv.Atoi(f[len(f)-1])
		if err != nil || l > 15 || dst > 127 {
			return bad(fmt.Errorf("stdprotect LEVEL (0-15, dst below 128)"))
		}
		cmd := byte(cmdProtectConnect)
		if f[0] == "stdunprotect" {
			cmd = cmdProtectDisconnect
		}
		if _, err := p.do(fmt.Sprintf("%s dst %d level %d", f[0], dst, l), a, []byte{cmd, byte(m<<4 | l), 0, byte(dst), byte(p.o.probeDev)}, a, b); err != nil {
			return false, err
		}
	case "pi": // pi LEVEL: 0x8A on SPARE_DST
		lv, err := levelArgs(f[1:], p.o.levels)
		if err != nil {
			return bad(err)
		}
		for _, l := range lv {
			if _, err := p.do(fmt.Sprintf("0x8A level %d", l), a, []byte{cmdExtProtectInterrogate, byte(m), byte(l), byte(dst >> 8), byte(dst)}, a, b); err != nil {
				return false, err
			}
		}
	case "devname": // devname N: 0x11
		if len(f) < 2 {
			return bad(fmt.Errorf("devname N"))
		}
		dev, err := strconv.Atoi(f[1])
		if err != nil {
			return bad(err)
		}
		if _, err := p.do(fmt.Sprintf("0x11 device %d", dev), a, []byte{cmdProtectDeviceNameRequest, byte(dev >> 7), byte(dev & 0x7F)}, a, b); err != nil {
			return false, err
		}
	case "connect": // connect LEVEL SRC on SPARE_DST, from A
		if len(f) < 3 {
			return bad(fmt.Errorf("connect LEVEL SRC"))
		}
		l, err1 := strconv.Atoi(f[1])
		src, err2 := strconv.Atoi(f[2])
		if err1 != nil || err2 != nil {
			return bad(fmt.Errorf("connect LEVEL SRC"))
		}
		if _, err := p.do(fmt.Sprintf("connect level %d src %d", l, src), a, swp08.ExtConnect(m, l, dst, src), a, b); err != nil {
			return false, err
		}
		now, err := p.interrogate(a, l, dst)
		if err != nil {
			return false, err
		}
		p.note("connect level %d src %d: now src %d", l, src, now)
	case "dump":
		d, err := p.dump(a)
		if err != nil {
			return false, err
		}
		p.showDump(d)
	case "sources":
		if err := p.showSources(a); err != nil {
			return false, err
		}
	case "restore", "cleanup":
		// cleanup opens its own session C; A and B stay open and keep listening.
		if f[0] == "restore" {
			p.lg.say("  restore runs the full cleanup: it also clears PROBE_DEV and allowed devices")
		}
		if err := p.cleanup(); err != nil {
			return false, err
		}
	default:
		return bad(fmt.Errorf("unknown %q", f[0]))
	}
	return false, nil
}

func (p *p2) showDump(d map[int][]protectEntry) {
	type key struct{ dst, dev int }
	byKey := map[key][]string{}
	for lv, es := range d {
		for _, e := range es {
			k := key{e.Dst, e.Device}
			byKey[k] = append(byKey[k], fmt.Sprintf("%d(%s)", lv, e.Raw))
		}
	}
	var keys []key
	for k := range byKey {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		return keys[i].dst < keys[j].dst || keys[i].dst == keys[j].dst && keys[i].dev < keys[j].dev
	})
	for _, k := range keys {
		sort.Slice(byKey[k], func(i, j int) bool {
			a, _ := strconv.Atoi(strings.Split(byKey[k][i], "(")[0])
			b, _ := strconv.Atoi(strings.Split(byKey[k][j], "(")[0])
			return a < b
		})
		p.note("dump: wire dst %d device %d on levels %s", k.dst, k.dev, strings.Join(byKey[k], " "))
	}
	if len(keys) == 0 {
		p.note("dump: no protects")
	}
}

func (p *p2) showSources(l *link) error {
	for _, name := range p.o.dsts {
		dst := p.base.Allowed[name]
		var moved []string
		for lv := 0; lv < p.o.levels; lv++ {
			now, err := p.interrogate(l, lv, dst)
			if err != nil {
				return err
			}
			if want := p.base.Sources[name][lv]; now != want {
				moved = append(moved, fmt.Sprintf("level %d: %d (baseline %d)", lv, now, want))
			}
		}
		if len(moved) == 0 {
			p.note("sources: %q as baseline", name)
		} else {
			p.note("sources: %q moved: %s", name, strings.Join(moved, ", "))
		}
	}
	return nil
}
