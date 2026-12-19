// methods2
// 你可以为自己声明的任意命名类型定义方法，不只是结构体。

// I AM NOT DONE
package main_test

import "testing"

// Celsius 是底层类型为 float64 的命名类型。
type Celsius float64

// Fahrenheit 把温度转换为华氏度：c*9/5 + 32。
func (c Celsius) Fahrenheit() float64 {
	// FIXME：把接收者转换为 float64，并应用 C→F 公式。
	return 0
}

func TestFahrenheit(t *testing.T) {
	if got := Celsius(100).Fahrenheit(); got != 212 {
		t.Errorf("100C: want 212F, got %v", got)
	}
	if got := Celsius(0).Fahrenheit(); got != 32 {
		t.Errorf("0C: want 32F, got %v", got)
	}
}
