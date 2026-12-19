// enums2
// 将 iota 常量与 String() 方法配对，获得可读的名字（以及通过 fmt 免费获得
// 漂亮打印，因为这样满足了 fmt.Stringer）。

// I AM NOT DONE
package main_test

import "testing"

type Color int

const (
	Red Color = iota
	Green
	Blue
)

// String 返回颜色的名称。
func (c Color) String() string {
	// FIXME：对颜色进行 switch 并返回其名称。
	return ""
}

func TestColorString(t *testing.T) {
	cases := map[Color]string{Red: "Red", Green: "Green", Blue: "Blue"}
	for c, want := range cases {
		if got := c.String(); got != want {
			t.Errorf("Color(%d).String() = %q, want %q", int(c), got, want)
		}
	}
}
