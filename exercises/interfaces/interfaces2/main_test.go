// interfaces2
// 实现 fmt.Stringer（String() string）可以控制值的打印方式。
// `var _ fmt.Stringer = p` 这一行是编译期检查，确认 Point
// 满足该接口。

// I AM NOT DONE
package main_test

import (
	"fmt"
	"testing"
)

type Point struct{ X, Y int }

// FIXME：实现 String()，以 "(X, Y)" 的形式返回该点。

func TestStringer(t *testing.T) {
	var _ fmt.Stringer = Point{} // 编译期检查：Point 必须满足 Stringer

	p := Point{X: 3, Y: 4}
	if got := fmt.Sprintf("%v", p); got != "(3, 4)" {
		t.Errorf("want (3, 4), got %s", got)
	}
}
