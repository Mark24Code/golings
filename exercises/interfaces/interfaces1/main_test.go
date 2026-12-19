// interfaces1
// 接口是一组方法签名。类型只要拥有这些方法就隐式（IMPLICITLY）满足它 ——
// 没有 "implements" 关键字。
// 为 Rectangle 和 Circle 添加 Area 方法，使两者都满足 Shape。

// I AM NOT DONE
package main_test

import (
	"math"
	"testing"
)

// 任何拥有 Area() float64 方法的类型都满足 Shape。
type Shape interface {
	Area() float64
}

type Rectangle struct{ W, H float64 }
type Circle struct{ R float64 }

// FIXME：为每个类型添加 Area 方法，使其满足 Shape。

func totalArea(shapes []Shape) float64 {
	var sum float64
	for _, s := range shapes {
		sum += s.Area()
	}
	return sum
}

func TestTotalArea(t *testing.T) {
	shapes := []Shape{Rectangle{W: 2, H: 3}, Circle{R: 1}}
	got := totalArea(shapes)
	want := 6.0 + math.Pi
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("want %v, got %v", want, got)
	}
}
