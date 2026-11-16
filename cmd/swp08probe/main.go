// Command swp08probe tests SW-P-08 protect commands on a router. Spike only, not product code.
//
// Phase 1 reads only: the send allowlist refuses every command that changes the router.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/sethdotfm/sode/internal/swp08"
)

// Commands the probe may send in Phase 1. None of them changes the router.
var phase1 = map[byte]bool{
	swp08.CmdDstNamesReq:        true, // 0x66
	swp08.CmdExtProtectDumpReq:  true, // 0x93
	swp08.CmdExtInterrogate:     true, // 0x81
	cmdExtProtectInterrogate:    true, // 0x8A
	cmdProtectDeviceNameRequest: true, // 0x11
}

const (
	cmdExtProtectInterrogate    = 0x8A
	cmdProtectDeviceNameRequest = 0x11
	cmdProtectDeviceNameResp    = 0x12
)

type opts struct {
	addr      string
	matrix    int
	levels    int
	dsts      []string
	probeDev  int
	knownDev  int
	knownNear int
	out       string
	piLevels  []int
}

func main() {
	var o opts
	var dsts string
	phase := flag.String("phase", "1", "1 (read only), 2a (steps 1-5), 2b (steps 7-8 and cleanup) or cleanup")
	baseline := flag.String("baseline", "", "phase1-results.json, needed by phase 2")
	std := flag.Bool("std", false, "phase 2b: also try the standard 0x0C and 0x0E")
	flag.StringVar(&o.addr, "addr", "127.0.0.1:8910", "router host:port")
	flag.IntVar(&o.matrix, "matrix", 0, "SW-P-08 matrix")
	flag.IntVar(&o.levels, "levels", 17, "wire levels 0..levels-1")
	flag.StringVar(&dsts, "dsts", "UDX  01,UDX  02,UDX  03,UDX  04", "allowed destination names, first is SPARE_DST")
	flag.IntVar(&o.probeDev, "dev", 126, "PROBE_DEV")
	flag.IntVar(&o.knownDev, "known-dev", 9, "device that already holds real protects")
	flag.IntVar(&o.knownNear, "known-dst", 65, "destination said to be protected by known-dev (wire or display, the dump decides)")
	flag.StringVar(&o.out, "out", "", "folder for the hex log and results")
	piLevels := flag.String("pi-levels", "0", "wire levels for the 0x8A step, comma separated")
	flag.Parse()
	o.dsts = strings.Split(dsts, ",")
	for _, s := range strings.Split(*piLevels, ",") {
		n, err := strconv.Atoi(s)
		if err != nil {
			fmt.Fprintln(os.Stderr, "bad -pi-levels")
			os.Exit(2)
		}
		o.piLevels = append(o.piLevels, n)
	}
	if o.out == "" {
		fmt.Fprintln(os.Stderr, "need -out")
		os.Exit(2)
	}
	if err := os.MkdirAll(o.out, 0o755); err != nil {
		panic(err)
	}
	if *phase != "1" {
		runPhase2(o, *phase, *baseline, *std)
		return
	}
	f, err := os.Create(filepath.Join(o.out, "phase1-hex.log"))
	if err != nil {
		panic(err)
	}
	defer f.Close()
	lg := &logger{f: f, t0: time.Now()}
	lg.say("phase 1 (read only) against %s, matrix %d, %d levels", o.addr, o.matrix, o.levels)

	a, err := dial("A", o.addr, lg, phase1)
	if err != nil {
		fail(lg, err)
	}
	defer a.close()
	res, err := phase1Run(a, lg, o)
	if res != nil {
		b, _ := json.MarshalIndent(res, "", "  ")
		_ = os.WriteFile(filepath.Join(o.out, "phase1-results.json"), b, 0o644)
	}
	if err != nil {
		fail(lg, err)
	}
	lg.say("phase 1 done; results in %s", o.out)
}

type protectEntry struct {
	Dst    int    `json:"dst"`
	Raw    string `json:"raw"`
	State  int    `json:"state"` // bits 4-5 of the high byte
	Device int    `json:"device"`
}

type timed struct {
	Sent   string  `json:"sent"`
	Reply  string  `json:"reply,omitempty"`
	Len    int     `json:"dataLen,omitempty"`
	Ms     float64 `json:"ms,omitempty"`
	Parsed any     `json:"parsed,omitempty"`
	Note   string  `json:"note,omitempty"`
}

type results struct {
	Matrix        int                        `json:"matrix"`
	DstCount      int                        `json:"dstCount"`
	Allowed       map[string]int             `json:"allowedWireDst"`
	Baseline      map[int][]protectEntry     `json:"protectBaseline"` // wire level -> non-zero entries
	DumpCount     map[int]int                `json:"dumpEntriesPerLevel"`
	DumpMs        map[int]float64            `json:"dumpMsPerLevel"`
	Devices       []int                      `json:"devicesInUse"`
	ProbeDevFree  bool                       `json:"probeDevFree"`
	Sources       map[string]map[int]int     `json:"sources"` // name -> wire level -> wire src (-1 no reply)
	InterrogateMs map[string]map[int]float64 `json:"interrogateMs"`
	ProtectInterr map[string]timed           `json:"protectInterrogate"`
	DeviceName    timed                      `json:"deviceName"`
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

func phase1Run(a *link, lg *logger, o opts) (*results, error) {
	r := &results{Matrix: o.matrix, Allowed: map[string]int{}, Baseline: map[int][]protectEntry{},
		DumpCount: map[int]int{}, DumpMs: map[int]float64{}, Sources: map[string]map[int]int{},
		InterrogateMs: map[string]map[int]float64{}, ProtectInterr: map[string]timed{}}

	// Destination names: standard 0x66, 12 chars (verified on the Ultrix).
	lg.say("step 0: destination names")
	if _, err := a.send(swp08.NamesReq(true, false, o.matrix, 0, 2)); err != nil {
		return r, err
	}
	got, err := a.collect(func(m []byte) bool { return m[0] == swp08.CmdDstNames }, nil, 1500*time.Millisecond, 30*time.Second)
	if err != nil {
		return r, err
	}
	names := map[int]string{}
	for _, m := range got {
		ev, err := swp08.Parse(m.msg)
		if err != nil || ev.Names == nil {
			lg.say("bad names message: %v", err)
			continue
		}
		for i, n := range ev.Names.Names {
			names[ev.Names.First+i] = n
		}
	}
	r.DstCount = len(names)
	lg.say("  %d destination names", len(names))
	for _, want := range o.dsts {
		var hits []int
		for d, n := range names {
			if n == want {
				hits = append(hits, d)
			}
		}
		if len(hits) != 1 {
			return r, fmt.Errorf("%w: destination %q matches %d times %v; ask Seth", errStop, want, len(hits), hits)
		}
		r.Allowed[want] = hits[0]
		lg.say("  %q = wire dst %d (display %d)", want, hits[0], hits[0]+1)
	}

	// Step 1: protect dump on every level.
	lg.say("step 1: protect dump, %d levels", o.levels)
	devs := map[int]bool{}
	for lv := 0; lv < o.levels; lv++ {
		at, err := a.send(swp08.ExtProtectDumpReq(o.matrix, lv, 0))
		if err != nil {
			return r, err
		}
		seen := 0
		got, err := a.collect(func(m []byte) bool {
			return m[0] == swp08.CmdExtProtectDump && len(m) >= 3 && int(m[2]) == lv
		}, func(g []rxMsg) bool {
			n := 0
			for _, m := range g {
				if len(m.msg) > 3 {
					n += int(m.msg[3])
				}
			}
			seen = n
			return len(names) > 0 && n >= len(names)
		}, time.Second, 15*time.Second)
		if err != nil {
			return r, err
		}
		if len(got) > 0 {
			r.DumpMs[lv] = ms(got[len(got)-1].at.Sub(at))
		}
		for _, m := range got {
			d := m.msg[1:]
			if len(d) < 5 {
				continue
			}
			count, first := int(d[2]), int(d[3])<<8|int(d[4])
			for i := 0; i < count && 6+i*2 < len(d); i++ {
				hi, lo := d[5+i*2], d[6+i*2]
				if hi == 0 && lo == 0 {
					continue
				}
				e := protectEntry{Dst: first + i, Raw: hexs([]byte{hi, lo}), State: int(hi >> 4 & 3), Device: int(hi&0x0F)<<8 | int(lo)}
				r.Baseline[lv] = append(r.Baseline[lv], e)
				devs[e.Device] = true
			}
		}
		r.DumpCount[lv] = seen
		lg.say("  level %d: %d messages, %d entries, %d non-zero", lv, len(got), seen, len(r.Baseline[lv]))
	}
	for d := range devs {
		r.Devices = append(r.Devices, d)
	}
	slices.Sort(r.Devices)
	r.ProbeDevFree = !devs[o.probeDev]
	lg.say("  devices in use: %v; PROBE_DEV %d free: %v", r.Devices, o.probeDev, r.ProbeDevFree)
	for name, d := range r.Allowed {
		for lv, es := range r.Baseline {
			for _, e := range es {
				if e.Dst == d {
					lg.say("  NOTE: %q is already protected on level %d by device %d (%s)", name, lv, e.Device, e.Raw)
				}
			}
		}
	}

	// Step 4 (known-good reads before the unverified ones): sources on the allowed destinations.
	lg.say("step 4: interrogate the allowed destinations on every level")
	for _, name := range o.dsts {
		d := r.Allowed[name]
		r.Sources[name] = map[int]int{}
		r.InterrogateMs[name] = map[int]float64{}
		for lv := 0; lv < o.levels; lv++ {
			at, err := a.send(swp08.ExtInterrogate(o.matrix, lv, d))
			if err != nil {
				return r, err
			}
			got, err := a.collect(func(m []byte) bool {
				return m[0] == swp08.CmdExtTally && len(m) >= 7 && int(m[2]) == lv && int(m[3])<<8|int(m[4]) == d
			}, func([]rxMsg) bool { return true }, time.Second, time.Second)
			if err != nil {
				return r, err
			}
			r.Sources[name][lv] = -1
			if len(got) > 0 {
				m := got[0].msg
				r.Sources[name][lv] = int(m[5])<<8 | int(m[6])
				r.InterrogateMs[name][lv] = ms(got[0].at.Sub(at))
			}
		}
		lg.say("  %q sources by wire level: %v", name, r.Sources[name])
	}

	// Step 2: 0x8A (unverified layout: matrix, level, dstHi, dstLo) on level 0.
	lg.say("step 2: 0x8A protect interrogate")
	targets := []struct {
		key string
		dst int
	}{{"SPARE_DST " + o.dsts[0], r.Allowed[o.dsts[0]]}}
	for _, e := range r.Baseline[0] {
		if e.Device == o.knownDev && (e.Dst == o.knownNear || e.Dst == o.knownNear-1) {
			targets = append(targets, struct {
				key string
				dst int
			}{fmt.Sprintf("dev %d wire dst %d", o.knownDev, e.Dst), e.Dst})
		}
	}
	if len(targets) == 1 {
		lg.say("  level 0 dump has no device %d protect on wire %d or %d", o.knownDev, o.knownNear-1, o.knownNear)
	}
	for _, t := range targets {
		for _, lv := range o.piLevels {
			key := fmt.Sprintf("%s level %d", t.key, lv)
			msg := []byte{cmdExtProtectInterrogate, byte(o.matrix), byte(lv), byte(t.dst >> 8), byte(t.dst)}
			at, err := a.send(msg)
			if err != nil {
				return r, err
			}
			got, err := a.collect(func(m []byte) bool { return m[0] == swp08.CmdExtProtectTally }, func([]rxMsg) bool { return true },
				1500*time.Millisecond, 1500*time.Millisecond)
			if err != nil {
				return r, err
			}
			res := timed{Sent: hexs(msg), Note: "no 0x8B in 1.5 s"}
			if len(got) > 0 {
				m := got[0].msg
				ev, perr := swp08.Parse(m)
				res = timed{Sent: hexs(msg), Reply: hexs(m), Len: len(m) - 1, Ms: ms(got[0].at.Sub(at)), Parsed: ev.Protects}
				if perr != nil {
					res.Note = perr.Error()
				}
			}
			r.ProtectInterr[key] = res
			lg.say("  %s: %+v", key, res)
		}
	}

	// Step 3: 0x11 for the known device. Standard layout guess: devDiv128, devMod128.
	lg.say("step 3: 0x11 protect device name, device %d", o.knownDev)
	msg := []byte{cmdProtectDeviceNameRequest, byte(o.knownDev >> 7), byte(o.knownDev & 0x7F)}
	at, err := a.send(msg)
	if err != nil {
		return r, err
	}
	got, err = a.collect(func(m []byte) bool { return m[0] == cmdProtectDeviceNameResp }, func([]rxMsg) bool { return true },
		1500*time.Millisecond, 1500*time.Millisecond)
	if err != nil {
		return r, err
	}
	r.DeviceName = timed{Sent: hexs(msg), Note: "no 0x12 in 1.5 s"}
	if len(got) > 0 {
		m := got[0].msg
		r.DeviceName = timed{Sent: hexs(msg), Reply: hexs(m), Len: len(m) - 1, Ms: ms(got[0].at.Sub(at)), Parsed: fmt.Sprintf("%q", printable(m[1:]))}
	}
	lg.say("  %+v", r.DeviceName)

	// Anything else the router sent while we worked (for example a 0x84 from another panel).
	time.Sleep(300 * time.Millisecond)
	for len(a.rx) > 0 {
		m := <-a.rx
		lg.say("  unsolicited: %s", hexs(m.msg))
	}
	return r, nil
}

func printable(b []byte) string {
	out := make([]byte, len(b))
	for i, c := range b {
		if c < 0x20 || c > 0x7e {
			c = '.'
		}
		out[i] = c
	}
	return string(out)
}
