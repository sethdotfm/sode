package swp08

import (
	"errors"
	"fmt"
	"strings"
)

// Extended variants are the general commands + 0x80 (16-bit src/dst, a full byte each for matrix and level).
const (
	CmdTally         = 0x03
	CmdConnected     = 0x04
	CmdTallyDumpByte = 0x16
	CmdTallyDumpWord = 0x17
	CmdSrcNamesReq   = 0x64
	CmdDstNamesReq   = 0x66
	CmdSrcNames      = 0x6A
	CmdDstNames      = 0x6B

	CmdExtInterrogate         = 0x81
	CmdExtConnect             = 0x82
	CmdExtTally               = 0x83
	CmdExtConnected           = 0x84
	CmdExtProtectInterrogate  = 0x8A
	CmdExtProtectTally        = 0x8B
	CmdExtProtectConnect      = 0x8C
	CmdExtProtectConnected    = 0x8D
	CmdExtProtectDisconnect   = 0x8E
	CmdExtProtectDisconnected = 0x8F
	CmdExtProtectDumpReq      = 0x93
	CmdExtProtectDump         = 0x94
	CmdExtTallyDumpReq        = 0x95
	CmdExtTallyDump           = 0x97
	CmdExtSrcNamesReq         = 0xE4
	CmdExtDstNamesReq         = 0xE6
	CmdExtSrcNames            = 0xEA
	CmdExtDstNames            = 0xEB
)

var nameLens = map[byte]int{0: 4, 1: 8, 2: 12, 3: 16}

func NameLenCode(chars int) (byte, error) {
	for c, n := range nameLens {
		if n == chars {
			return c, nil
		}
	}
	return 0, fmt.Errorf("swp08: name length %d not one of 4, 8, 12, 16", chars)
}

func NamesPerMsg(code byte) int {
	switch code {
	case 0:
		return 32
	case 1:
		return 16
	case 2:
		return 10
	default:
		return 8
	}
}

type Crosspoint struct {
	Matrix, Level int
	Dst, Src      int
	Cmd           byte // message it came from: Connected means it is a new change
}

func (x Crosspoint) Changed() bool { return x.Cmd == CmdConnected || x.Cmd == CmdExtConnected }

type NameBlock struct {
	Dest          bool
	Matrix, Level int
	First         int
	Names         []string
}

// Kind is the router's details value: KindProtect or KindRouterLock when Protected, 0 when not. Device is who set it.
type Protect struct {
	Matrix, Level int
	Dst           int
	Protected     bool
	Kind          int
	Device        int
}

// The Ultrix's details values (2026-11-16): a Protect only the device that set it can clear, and a Router lock from
// DashBoard or a panel. SW-P-08 can set only a Protect. 3 was not seen.
const (
	KindProtect    = 1
	KindRouterLock = 2
)

type Event struct {
	Cmd         byte
	Crosspoints []Crosspoint
	Protects    []Protect
	Names       *NameBlock
	Salvo       *SalvoAck // 122, 123 or 250
}

func ExtInterrogate(matrix, level, dst int) []byte {
	return []byte{CmdExtInterrogate, byte(matrix), byte(level), byte(dst >> 8), byte(dst)}
}

func ExtConnect(matrix, level, dst, src int) []byte {
	return xp(CmdExtConnect, matrix, level, dst, src)
}

func ExtTally(matrix, level, dst, src int) []byte {
	return xp(CmdExtTally, matrix, level, dst, src)
}

func ExtConnected(matrix, level, dst, src int) []byte {
	return xp(CmdExtConnected, matrix, level, dst, src)
}

func xp(cmd byte, matrix, level, dst, src int) []byte {
	return []byte{cmd, byte(matrix), byte(level), byte(dst >> 8), byte(dst), byte(src >> 8), byte(src)}
}

// ExtProtectChange builds a 7-byte 0x8B, 0x8D or 0x8F in the Ultrix's order. Details is 0 when not protected.
func ExtProtectChange(cmd byte, matrix, level, details, dst, device int) []byte {
	return []byte{cmd, byte(matrix), byte(level), byte(details), byte(dst >> 8), byte(dst), byte(device >> 8), byte(device)}
}

// ExtProtectConnect sets a Protect on one level of dst for device (0x8C); the router answers 0x8D. One message covers one
// level.
func ExtProtectConnect(matrix, level, dst, device int) []byte {
	return xp(CmdExtProtectConnect, matrix, level, dst, device)
}

// ExtProtectDisconnect frees the Protect on one level of dst (0x8E); the router answers 0x8F. Only the device that
// set it frees it: another number gets an ACK and nothing else.
func ExtProtectDisconnect(matrix, level, dst, device int) []byte {
	return xp(CmdExtProtectDisconnect, matrix, level, dst, device)
}

func ExtProtectDumpReq(matrix, level, firstDst int) []byte {
	return []byte{CmdExtProtectDumpReq, byte(matrix), byte(level), byte(firstDst >> 8), byte(firstDst)}
}

func ExtTallyDumpReq(matrix, level int) []byte {
	return []byte{CmdExtTallyDumpReq, byte(matrix), byte(level)}
}

func ExtTallyDump(matrix, level, firstDst int, srcs []int) []byte {
	m := []byte{CmdExtTallyDump, byte(matrix), byte(level), byte(len(srcs)), byte(firstDst >> 8), byte(firstDst)}
	for _, s := range srcs {
		m = append(m, byte(s>>8), byte(s))
	}
	return m
}

func NamesReq(dest, ext bool, matrix, level int, lenCode byte) []byte {
	if ext {
		cmd := byte(CmdExtSrcNamesReq)
		if dest {
			cmd = CmdExtDstNamesReq
		}
		return []byte{cmd, byte(matrix), byte(level), lenCode}
	}
	cmd := byte(CmdSrcNamesReq)
	if dest {
		cmd = CmdDstNamesReq
	}
	return []byte{cmd, byte(matrix<<4 | level&0x0f), lenCode}
}

// Fields a message does not carry are -1.
type Request struct {
	Kind          string
	Matrix, Level int
	Dst, Src      int
	Group         int
	Clear         bool
	Device        int
}

func DescribeTx(m []byte) Request {
	r := Request{Kind: "other", Matrix: -1, Level: -1, Dst: -1, Src: -1, Group: -1, Device: -1}
	if len(m) == 0 {
		return r
	}
	d := m[1:]
	word := func(i int) int { return int(d[i])<<8 | int(d[i+1]) }
	switch {
	case m[0] == CmdExtConnect && len(d) >= 6:
		r = Request{Kind: "connect", Matrix: int(d[0]), Level: int(d[1]), Dst: word(2), Src: word(4), Group: -1, Device: -1}
	case m[0] == CmdConnectOnGo && len(d) >= 5:
		x := stagedOf(d)
		r = Request{Kind: "salvoStage", Matrix: x.Matrix, Level: x.Level, Dst: x.Dst, Src: x.Src, Group: x.Group, Device: -1}
	case m[0] == CmdExtConnectOnGo && len(d) >= 7:
		x := extStagedOf(d)
		r = Request{Kind: "salvoStageExt", Matrix: x.Matrix, Level: x.Level, Dst: x.Dst, Src: x.Src, Group: x.Group, Device: -1}
	case m[0] == CmdGoSalvo && len(d) >= 2:
		r = Request{Kind: "salvoGo", Matrix: -1, Level: -1, Dst: -1, Src: -1, Group: int(d[1] & 0x7f), Clear: d[0] == 1, Device: -1}
	case m[0] == CmdExtInterrogate && len(d) >= 4:
		r = Request{Kind: "interrogate", Matrix: int(d[0]), Level: int(d[1]), Dst: word(2), Src: -1, Group: -1, Device: -1}
	case m[0] == CmdExtTallyDumpReq && len(d) >= 2:
		r = Request{Kind: "tallyDump", Matrix: int(d[0]), Level: int(d[1]), Dst: -1, Src: -1, Group: -1, Device: -1}
	case (m[0] == CmdExtProtectConnect || m[0] == CmdExtProtectDisconnect) && len(d) >= 6:
		r = Request{Kind: "protectSet", Matrix: int(d[0]), Level: int(d[1]), Dst: word(2), Src: -1, Group: -1, Device: word(4)}
		if m[0] == CmdExtProtectDisconnect {
			r.Kind = "protectClear"
		}
	case m[0] == CmdExtProtectDumpReq && len(d) >= 4:
		r = Request{Kind: "protectDump", Matrix: int(d[0]), Level: int(d[1]), Dst: word(2), Src: -1, Group: -1, Device: -1}
	// Names are not per level, whatever the request's level byte says.
	case (m[0] == CmdExtSrcNamesReq || m[0] == CmdExtDstNamesReq) && len(d) >= 2:
		r = Request{Kind: "srcNames", Matrix: int(d[0]), Level: -1, Dst: -1, Src: -1, Group: -1, Device: -1}
		if m[0] == CmdExtDstNamesReq {
			r.Kind = "dstNames"
		}
	case (m[0] == CmdSrcNamesReq || m[0] == CmdDstNamesReq) && len(d) >= 1:
		r = Request{Kind: "srcNames", Matrix: int(d[0] >> 4), Level: -1, Dst: -1, Src: -1, Group: -1, Device: -1}
		if m[0] == CmdDstNamesReq {
			r.Kind = "dstNames"
		}
	}
	return r
}

func NamesResp(dest, ext bool, matrix, level int, lenCode byte, first int, names []string) []byte {
	n := nameLens[lenCode]
	var m []byte
	if ext {
		cmd := byte(CmdExtSrcNames)
		if dest {
			cmd = CmdExtDstNames
		}
		m = []byte{cmd, byte(matrix), byte(level)}
	} else {
		cmd := byte(CmdSrcNames)
		if dest {
			cmd = CmdDstNames
		}
		m = []byte{cmd, byte(matrix<<4 | level&0x0f)}
	}
	m = append(m, lenCode, byte(first>>8), byte(first), byte(len(names)))
	for _, s := range names {
		b := []byte(s)
		if len(b) > n {
			b = b[:n]
		}
		m = append(m, b...)
		m = append(m, []byte(strings.Repeat(" ", n-len(b)))...)
	}
	return m
}

func Parse(msg []byte) (Event, error) {
	if len(msg) == 0 {
		return Event{}, ErrShort
	}
	ev := Event{Cmd: msg[0]}
	d := msg[1:]
	short := func(n int) error {
		if len(d) < n {
			return fmt.Errorf("swp08: cmd 0x%02X: %d data bytes, need %d", msg[0], len(d), n)
		}
		return nil
	}

	switch msg[0] {
	case CmdTally, CmdConnected:
		if err := short(4); err != nil {
			return ev, err
		}
		ev.Crosspoints = []Crosspoint{{
			Matrix: int(d[0] >> 4),
			Level:  int(d[0] & 0x0f),
			Dst:    int(d[1]>>4&0x07)*128 + int(d[2]&0x7f),
			Src:    int(d[1]&0x07)*128 + int(d[3]&0x7f),
		}}

	case CmdExtTally, CmdExtConnected:
		if err := short(6); err != nil {
			return ev, err
		}
		ev.Crosspoints = []Crosspoint{{
			Matrix: int(d[0]),
			Level:  int(d[1]),
			Dst:    int(d[2])<<8 | int(d[3]),
			Src:    int(d[4])<<8 | int(d[5]),
		}}

	case CmdTallyDumpByte:
		if err := short(3); err != nil {
			return ev, err
		}
		count, first := int(d[1]), int(d[2])
		if err := short(3 + count); err != nil {
			return ev, err
		}
		for i := 0; i < count; i++ {
			ev.Crosspoints = append(ev.Crosspoints, Crosspoint{
				Matrix: int(d[0] >> 4), Level: int(d[0] & 0x0f),
				Dst: first + i, Src: int(d[3+i]),
			})
		}

	case CmdTallyDumpWord:
		if err := short(4); err != nil {
			return ev, err
		}
		ev.Crosspoints = dumpWords(int(d[0]>>4), int(d[0]&0x0f), d[1:])
		if ev.Crosspoints == nil {
			return ev, errTruncDump
		}

	case CmdExtTallyDump:
		if err := short(5); err != nil {
			return ev, err
		}
		ev.Crosspoints = dumpWords(int(d[0]), int(d[1]), d[2:])
		if ev.Crosspoints == nil {
			return ev, errTruncDump
		}

	case CmdExtProtectTally, CmdExtProtectConnected, CmdExtProtectDisconnected:
		var p Protect
		switch len(d) {
		case 6: // matrix, level, dst(2), state+device(2) — same packing as the dump
			p = Protect{Matrix: int(d[0]), Level: int(d[1]), Dst: int(d[2])<<8 | int(d[3])}
			p.Kind, p.Device = protectWord(d[4], d[5])
		case 7: // matrix, level, details, dst(2), device(2): the Ultrix's order, seen 2026-11-16
			// Details is not 0 when protected (docs/agents/router-verified.md); the Ultrix sends 1 or 2. A value
			// outside 0-3 is still protected and reads as a Router lock, which Sode does not clear.
			p = Protect{Matrix: int(d[0]), Level: int(d[1]), Dst: int(d[3])<<8 | int(d[4]),
				Kind: int(d[2]), Device: int(d[5])<<8 | int(d[6])}
			if p.Kind > 3 {
				p.Kind = KindRouterLock
			}
		default:
			return ev, fmt.Errorf("swp08: cmd 0x%02X: unexpected length %d", msg[0], len(d))
		}
		if msg[0] == CmdExtProtectDisconnected {
			p.Kind = 0
		}
		p.Protected = p.Kind != 0
		ev.Protects = []Protect{p}

	case CmdExtProtectDump:
		// matrix, level, count, firstDst(2), count × state+device(2).
		// Verified against a Ross Ultrix.
		if err := short(5); err != nil {
			return ev, err
		}
		count, first := int(d[2]), int(d[3])<<8|int(d[4])
		if err := short(5 + count*2); err != nil {
			return ev, err
		}
		if first+count > 0x10000 {
			return ev, errDumpRange
		}
		for i := 0; i < count; i++ {
			p := Protect{Matrix: int(d[0]), Level: int(d[1]), Dst: first + i}
			p.Kind, p.Device = protectWord(d[5+i*2], d[6+i*2])
			p.Protected = p.Kind != 0
			ev.Protects = append(ev.Protects, p)
		}

	case CmdSrcNames, CmdDstNames:
		if err := short(5); err != nil {
			return ev, err
		}
		nb, err := names(msg[0] == CmdDstNames, int(d[0]>>4), int(d[0]&0x0f), d[1:])
		ev.Names = nb
		return ev, err

	case CmdConnectOnGoAck:
		if err := short(5); err != nil {
			return ev, err
		}
		x := stagedOf(d)
		ev.Salvo = &SalvoAck{Cmd: msg[0], Matrix: x.Matrix, Level: x.Level, Dst: x.Dst, Src: x.Src, Group: x.Group, Status: -1}

	case CmdExtConnectOnGoAck:
		if err := short(7); err != nil {
			return ev, err
		}
		x := extStagedOf(d)
		ev.Salvo = &SalvoAck{Cmd: msg[0], Matrix: x.Matrix, Level: x.Level, Dst: x.Dst, Src: x.Src, Group: x.Group, Status: -1, Ext: true}

	case CmdGoDoneAck:
		if err := short(2); err != nil {
			return ev, err
		}
		ev.Salvo = &SalvoAck{Cmd: msg[0], Matrix: -1, Level: -1, Dst: -1, Src: -1, Group: int(d[1] & 0x7f), Status: int(d[0])}

	case CmdExtSrcNames, CmdExtDstNames:
		if err := short(6); err != nil {
			return ev, err
		}
		nb, err := names(msg[0] == CmdExtDstNames, int(d[0]), int(d[1]), d[2:])
		ev.Names = nb
		return ev, err
	}
	for i := range ev.Crosspoints {
		ev.Crosspoints[i].Cmd = msg[0]
	}
	return ev, nil
}

var (
	errTruncDump = errors.New("swp08: tally dump truncated or past dst 65535")
	errDumpRange = errors.New("swp08: protect dump past dst 65535")
)

// protectWord unpacks a protect entry: the kind in bits 4-5 of the high byte
// (0 = not protected), device number in the rest.
// Keep in step with ProtectWord.
func protectWord(hi, lo byte) (kind, device int) {
	return int(hi >> 4 & 0x03), int(hi&0x0F)<<8 | int(lo)
}

// dumpWords parses: count, firstDst(2), count × src(2). Nil if truncated or past dst 65535.
func dumpWords(matrix, level int, d []byte) []Crosspoint {
	count := int(d[0])
	first := int(d[1])<<8 | int(d[2])
	if len(d) < 3+count*2 || first+count > 0x10000 {
		return nil
	}
	xps := make([]Crosspoint, 0, count)
	for i := 0; i < count; i++ {
		o := 3 + i*2
		xps = append(xps, Crosspoint{
			Matrix: matrix, Level: level,
			Dst: first + i, Src: int(d[o])<<8 | int(d[o+1]),
		})
	}
	return xps
}

// names parses: lenCode, first(2), count, names.
func names(dest bool, matrix, level int, d []byte) (*NameBlock, error) {
	count := int(d[3])
	nb := &NameBlock{Dest: dest, Matrix: matrix, Level: level, First: int(d[1])<<8 | int(d[2])}
	if count == 0 {
		return nb, nil
	}
	if nb.First+count > 0x10000 {
		return nil, fmt.Errorf("swp08: names %d to %d pass 65535", nb.First, nb.First+count-1)
	}
	rest := d[4:]
	size, ok := nameLens[d[0]]
	if !ok || size*count > len(rest) {
		// A length code that does not fit: accept the rest only when it splits evenly into a valid name length.
		size = 0
		if each := len(rest) / count; len(rest)%count == 0 {
			if _, err := NameLenCode(each); err == nil {
				size = each
			}
		}
	}
	if size == 0 {
		return nil, fmt.Errorf("swp08: names message too short for %d names", count)
	}
	for i := 0; i < count; i++ {
		raw := string(rest[i*size : (i+1)*size])
		nb.Names = append(nb.Names, strings.TrimRight(raw, " \x00"))
	}
	return nb, nil
}

// ProtectWord packs a protect dump entry the way protectWord unpacks it. State is 0 when not protected.
func ProtectWord(state, device int) (hi, lo byte) {
	return byte(state&0x03)<<4 | byte(device>>8&0x0F), byte(device)
}
