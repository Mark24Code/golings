// binary1
// 解码一个固定大小的大端序头部。

// I AM NOT DONE
package main_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"testing"
)

// HeaderSize 是 Header 的线上大小：六个 16 位字段。
const HeaderSize = 12

// Header 是一个十二字节的消息头部。每个字段都是网络字节序（大端序，最高
// 有效字节在前）的 uint16——这正是"网络字节序"的含义，也是为什么该结构体
// 中 Go 字段的顺序并不能说明字节的顺序。
type Header struct {
	ID        uint16
	Flags     uint16
	Questions uint16
	Answers   uint16
	Authority uint16
	Extra     uint16
}

// DecodeHeader 从 r 中精确读取 HeaderSize 个字节并解码它们。
//
// 提前结束的流是 io.ErrUnexpectedEOF，而不是 io.EOF：EOF 表示"什么都没有"，
// 而半个头部表示"有内容，但被截断了"。io.ReadFull 会替你划出这个区别。
func DecodeHeader(r io.Reader) (Header, error) {
	var buf [HeaderSize]byte
	// FIXME：从 r 填充 buf——全部填满，否则报告读取不完整——然后从中
	// 解码六个字段。每个字段占两个字节，按顺序排列。
	_ = io.ReadFull
	return Header{
		ID: binary.BigEndian.Uint16(buf[0:2]),
	}, nil
}

// EncodeHeader 是逆操作：HeaderSize 个字节，相同的顺序，相同的字节序。
func EncodeHeader(h Header) []byte {
	buf := make([]byte, HeaderSize)
	binary.BigEndian.PutUint16(buf[0:2], h.ID)
	// FIXME：其余五个字段，按相同的顺序和相同的字节序。
	return buf
}

var wire = []byte{
	0x04, 0xd2, // ID        = 1234
	0x81, 0x80, // Flags     = 0x8180
	0x00, 0x01, // Questions = 1
	0x00, 0x02, // Answers   = 2
	0x00, 0x00, // Authority = 0
	0x00, 0x00, // Extra     = 0
}

func TestDecodeHeader(t *testing.T) {
	got, err := DecodeHeader(bytes.NewReader(wire))
	if err != nil {
		t.Fatal(err)
	}
	want := Header{ID: 1234, Flags: 0x8180, Questions: 1, Answers: 2}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// 小端序会把 0x04d2 读成 0xd204 = 53764。这就是整个 bug。
func TestDecodeHeaderIsBigEndian(t *testing.T) {
	h, err := DecodeHeader(bytes.NewReader(wire))
	if err != nil {
		t.Fatal(err)
	}
	if h.ID == 0xd204 {
		t.Fatal("the bytes were read little-endian; the wire is big-endian")
	}
	if h.ID != 0x04d2 {
		t.Errorf("ID = %#04x, want 0x04d2", h.ID)
	}
}

func TestDecodeHeaderShortInput(t *testing.T) {
	_, err := DecodeHeader(bytes.NewReader(wire[:5]))
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("err = %v, want io.ErrUnexpectedEOF", err)
	}
}

func TestHeaderRoundTrips(t *testing.T) {
	h := Header{ID: 0xbeef, Flags: 0x0100, Questions: 1, Extra: 7}
	got, err := DecodeHeader(bytes.NewReader(EncodeHeader(h)))
	if err != nil {
		t.Fatal(err)
	}
	if got != h {
		t.Errorf("round trip: got %+v, want %+v", got, h)
	}
	if n := len(EncodeHeader(h)); n != HeaderSize {
		t.Errorf("encoded %d bytes, want %d", n, HeaderSize)
	}
}
