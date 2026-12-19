// typealias2
// 可以为定义类型挂载方法。给 Celsius 一个 String() 方法，
// fmt 包就会自动使用它（fmt.Stringer 接口）。

// I AM NOT DONE
package main_test

import (
	"fmt"
	"testing"
)

type Celsius float64

// FIXME：在 Celsius 上实现 String()，使其格式化为 "25°C"。在内部
// 使用 float64(c)——调用 fmt.Sprint(c) 会无限递归。
//   func (c Celsius) String() string { return fmt.Sprintf("%g°C", float64(c)) }

func TestCelsiusString(t *testing.T) {
	got := fmt.Sprint(Celsius(25))
	if got != "25°C" {
		t.Errorf("want 25°C, got %q", got)
	}
}
