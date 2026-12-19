// methods1
// 方法把行为附加到类型上。值接收者（r Rectangle）作用于副本，
// 只能读取；指针接收者（r *Rectangle）可以修改原值。请实现两者。

// I AM NOT DONE
package main_test

import "testing"

type Rectangle struct {
	Width, Height float64
}

// Area 返回 Width*Height。值接收者——它只读取。
func (r Rectangle) Area() float64 {
	// FIXME：返回两条边的乘积。
	return 0
}

// Scale 把两条边都原地乘以 factor。指针接收者——它会修改。
func (r *Rectangle) Scale(factor float64) {
	// FIXME：把两条边都乘以 factor（指针接收者原地修改）。
}

func TestArea(t *testing.T) {
	r := Rectangle{Width: 3, Height: 4}
	if r.Area() != 12 {
		t.Errorf("want 12, got %v", r.Area())
	}
}

func TestScale(t *testing.T) {
	r := Rectangle{Width: 3, Height: 4}
	r.Scale(2)
	if r.Width != 6 || r.Height != 8 {
		t.Errorf("want 6x8, got %vx%v", r.Width, r.Height)
	}
	if r.Area() != 48 {
		t.Errorf("want area 48 after scaling, got %v", r.Area())
	}
}
