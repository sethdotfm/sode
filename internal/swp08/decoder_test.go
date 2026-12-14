package swp08

import (
	"bytes"
	"errors"
	"fmt"
	"testing"
)

// A message needs at least a command, BTC and CHK. Two bytes with a good checksum are still too short.
func TestDecoderShortMessage(t *testing.T) {
	for _, in := range [][]byte{
		{DLE, STX, DLE, ETX},
		{DLE, STX, 0x00, DLE, ETX},
		{DLE, STX, 0x00, 0x00, DLE, ETX},
	} {
		fs := decodeAll(t, in)
		if len(fs) != 1 || fs[0].Kind != KindBad || fs[0].Err != ErrShort {
			t.Errorf("% X: frames %+v, want one bad frame with ErrShort", in, fs)
		}
	}
}

// A BTC that does not agree with the data length is reported, but the message is kept: the checksum is good.
func TestDecoderWrongByteCount(t *testing.T) {
	// data 01 02, BTC 05 (should be 02), CHK F8: 01+02+05+F8 = 0x100.
	fs := decodeAll(t, []byte{DLE, STX, 0x01, 0x02, 0x05, 0xF8, DLE, ETX})
	if len(fs) != 1 || fs[0].Kind != KindMsg || !bytes.Equal(fs[0].Msg, []byte{0x01, 0x02}) {
		t.Fatalf("frames %+v, want one message 01 02", fs)
	}
	if fs[0].Err == nil || !errors.Is(fs[0].Err, ErrBTC) {
		t.Fatalf("Err = %v, want ErrBTC", fs[0].Err)
	}
}

// DLE followed by a byte that has no meaning ends the message as bad. The next frame decodes normally.
func TestDecoderFraming(t *testing.T) {
	good := Encode([]byte{0x01, 0x00})
	in := append([]byte{DLE, STX, 0x01, DLE, 0x7F, 0x02, DLE, ETX}, good...)
	fs := decodeAll(t, in)
	if len(fs) != 2 {
		t.Fatalf("frames %+v, want a bad frame then a message", fs)
	}
	if fs[0].Kind != KindBad || fs[0].Err != ErrFraming {
		t.Errorf("first frame %+v, want bad with ErrFraming", fs[0])
	}
	if fs[1].Kind != KindMsg || !bytes.Equal(fs[1].Msg, []byte{0x01, 0x00}) {
		t.Errorf("second frame %+v, want message 01 00", fs[1])
	}
}

// BTC is one byte, so the longest message is 255 data bytes + BTC + CHK = 257. A body of 259 bytes is too long,
// even when its checksum is good.
func TestDecoderOverflow(t *testing.T) {
	data := bytes.Repeat([]byte{0x20}, 255)
	fs := decodeAll(t, Encode(data))
	if len(fs) != 1 || fs[0].Kind != KindMsg || fs[0].Err != nil || !bytes.Equal(fs[0].Msg, data) {
		t.Fatalf("255 data bytes: %s; want one message", summary(fs))
	}

	// 257 zero data bytes, BTC 01 (257 in one byte), CHK FF: the sum is 0x100.
	in := []byte{DLE, STX}
	in = append(in, make([]byte, 257)...)
	in = append(in, 0x01, 0xFF, DLE, ETX)
	fs = decodeAll(t, in)
	if len(fs) != 1 || fs[0].Kind != KindBad || fs[0].Err != ErrOverflow {
		t.Fatalf("259-byte body: %s; want one bad frame with ErrOverflow", summary(fs))
	}
}

// summary gives the kind and error of each frame, without the long message bytes.
func summary(fs []Frame) string {
	s := fmt.Sprintf("%d frames", len(fs))
	for _, f := range fs {
		s += fmt.Sprintf(" [kind %d, %d bytes, err %v]", f.Kind, len(f.Msg), f.Err)
	}
	return s
}

// A DLE ACK in the middle of a message ends that message: the bytes after it are not part of a frame.
func TestDecoderAckMidMessage(t *testing.T) {
	fs := decodeAll(t, []byte{DLE, STX, 0x01, 0x02, DLE, ACK, 0x05, DLE, ETX})
	if len(fs) != 1 || fs[0].Kind != KindAck {
		t.Fatalf("frames %+v, want only the ACK", fs)
	}
}
