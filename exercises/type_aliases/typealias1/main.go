// typealias1
// 像 `type Celsius float64` 这样的定义类型与 float64 是独立的——Go 不会
// 在没有显式转换的情况下混用两者，这在编译期阻止意外的单位
// 混淆。

// I AM NOT DONE
package main

import "fmt"

type Celsius float64

// toFahrenheit 接受一个普通的 float64。
func toFahrenheit(c float64) float64 {
	return c*9/5 + 32
}

func main() {
	var boiling Celsius = 100
	// FIXME：toFahrenheit 需要 float64，但 boiling 是 Celsius。在调用处
	// 用 float64(boiling) 显式转换它。
	fmt.Printf("%.0f°F\n", toFahrenheit(boiling))
}
