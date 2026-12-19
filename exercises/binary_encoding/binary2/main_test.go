// binary2
// 打包和解包位域。

// I AM NOT DONE
package main_test

import "testing"

// 消息头部的十六个标志位，从最高有效位开始排列：
//
//	 0  1  2  3  4  5  6  7  8  9 10 11 12 13 14 15
//	┌──┬────────────┬──┬──┬──┬──┬────────┬──────────┐
//	│QR│   opcode   │AA│TC│RD│RA│ zero   │  rcode   │
//	└──┴────────────┴──┴──┴──┴──┴────────┴──────────┘
//	 1       4        1  1  1  1     3         4      位
//
// 一个字段由一个宽度和一个移位组成。读取一个字段是"把它右移到第 0 位，
// 然后掩掉比该字段更宽的所有位"；写入一个字段则是反过来。掩码正是阻止
// 一个 5 位的值破坏其相邻字段的东西。
type Flags struct {
	Response    bool  // QR
	Opcode      uint8 // 4 位
	Authorative bool  // AA
	Truncated   bool  // TC
	Recursion   bool  // RD
	Available   bool  // RA
	Rcode       uint8 // 4 位
}

// ParseFlags 解包这个十六位的标志字。
func ParseFlags(w uint16) Flags {
	// FIXME：把每个字段右移到第 0 位，并掩码到它自己的宽度。
	// Response 已经完成；其余六个遵循相同的两个步骤。
	return Flags{
		Response: w>>15&1 == 1,
	}
}

// PackFlags 是逆操作。三个保留位保持为零。
func PackFlags(f Flags) uint16 {
	var w uint16
	if f.Response {
		w |= 1 << 15
	}
	// FIXME：用 OR 合入其余字段。在移位之前先把多位的字段掩码：
	// 一个值为 0xff 的 Opcode 绝不能溢出到它两侧的位。
	return w
}

func TestParseFlags(t *testing.T) {
	// 0x8180 = 1000 0001 1000 0000：这是一个响应，期望递归且递归可用，
	// 没有错误。
	got := ParseFlags(0x8180)
	want := Flags{Response: true, Recursion: true, Available: true}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestParseFlagsWideFields(t *testing.T) {
	// 0x7803 = 0111 1000 0000 0011：opcode 为 15，rcode 为 3，没有其他位被置位。
	got := ParseFlags(0x7803)
	if got.Opcode != 15 {
		t.Errorf("Opcode = %d, want 15", got.Opcode)
	}
	if got.Rcode != 3 {
		t.Errorf("Rcode = %d, want 3", got.Rcode)
	}
	if got.Response {
		t.Error("Response is set; bit 15 is clear in 0x7803")
	}
}

func TestPackFlagsRoundTrips(t *testing.T) {
	for _, w := range []uint16{0x0000, 0x8180, 0x7803, 0x0100, 0xf80f} {
		if got := PackFlags(ParseFlags(w)); got != w {
			t.Errorf("round trip of %#04x gave %#04x", w, got)
		}
	}
}

// 比其槽位更宽的字段绝不能渗入下一个字段。
func TestPackFlagsMasksOverwideValues(t *testing.T) {
	got := PackFlags(Flags{Opcode: 0xff, Rcode: 0xff})
	if want := uint16(0x780f); got != want {
		t.Errorf("got %#04x, want %#04x — mask each field to its width", got, want)
	}
}
