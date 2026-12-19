// binary3
// 从流中读取长度前缀帧。

// I AM NOT DONE
package main_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"testing"
)

// MaxFrame 是 ReadFrame 会接受的最大负载。
const MaxFrame = 1 << 20

// ErrFrameTooLarge 在长度前缀超过 MaxFrame 时返回。
var ErrFrameTooLarge = errors.New("frame too large")

// ReadFrame 读取一条长度前缀消息：一个四字节的大端序长度，
// 然后正好那么多字节的负载。
//
// 长度受攻击者控制，所以在信任它之前会先检查它。用来自网络且未经检查的 n
// 执行 make([]byte, n)，就是四字节头部变成一个四 GB 分配的途径。
//
// 流的干净结束——一点都不剩——是 io.EOF，意味着发送方已经发完。
// 被截断的帧是 io.ErrUnexpectedEOF，意味着它没有发完。
func ReadFrame(r io.Reader) ([]byte, error) {
	// FIXME：读取四字节长度，然后正好读取那么多字节的负载。在分配之前
	// 对照 MaxFrame 检查长度——它来自网络，所以不该信任它——当它越界时
	// 包装 ErrFrameTooLarge。
	_ = io.ReadFull
	return nil, fmt.Errorf("ReadFrame is not implemented")
}

// WriteFrame 以相同格式写入一帧。
func WriteFrame(w io.Writer, payload []byte) error {
	var lenBuf [4]byte
	binary.BigEndian.PutUint32(lenBuf[:], uint32(len(payload)))
	if _, err := w.Write(lenBuf[:]); err != nil {
		return err
	}
	_, err := w.Write(payload)
	return err
}

func TestReadFrame(t *testing.T) {
	stream := []byte{0, 0, 0, 5, 'h', 'e', 'l', 'l', 'o'}
	got, err := ReadFrame(bytes.NewReader(stream))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "hello" {
		t.Errorf("got %q, want %q", got, "hello")
	}
}

// 分帧的存在就是为了让多条消息共享同一个流：reader 必须在每条负载的末尾
// 停下，而不是把可用的内容都读走。
func TestReadFrameManyFromOneStream(t *testing.T) {
	var buf bytes.Buffer
	for _, msg := range []string{"one", "", "three"} {
		if err := WriteFrame(&buf, []byte(msg)); err != nil {
			t.Fatal(err)
		}
	}

	for _, want := range []string{"one", "", "three"} {
		got, err := ReadFrame(&buf)
		if err != nil {
			t.Fatalf("reading %q: %v", want, err)
		}
		if string(got) != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
	if _, err := ReadFrame(&buf); !errors.Is(err, io.EOF) {
		t.Errorf("after the last frame: %v, want io.EOF", err)
	}
}

func TestReadFrameTruncatedPayload(t *testing.T) {
	stream := []byte{0, 0, 0, 5, 'h', 'e'}
	_, err := ReadFrame(bytes.NewReader(stream))
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("err = %v, want io.ErrUnexpectedEOF", err)
	}
}

// 长度声称是 4 GiB，而流里什么都没有。先分配就是一行代码的拒绝服务攻击。
func TestReadFrameRejectsAbsurdLength(t *testing.T) {
	stream := []byte{0xff, 0xff, 0xff, 0xff}
	_, err := ReadFrame(bytes.NewReader(stream))
	if !errors.Is(err, ErrFrameTooLarge) {
		t.Errorf("err = %v, want ErrFrameTooLarge", err)
	}
}
