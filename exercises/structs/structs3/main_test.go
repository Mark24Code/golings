// structs3
// 为结构体挂载一个方法。
//
// 一个返回格式化字符串的方法很容易出现细微错误——名字之间
// 少一个空格仍然可以编译。测试会固定确切的字符串结果。

// I AM NOT DONE
package main_test

import "testing"

type Person struct {
	firstName string
	lastName  string
}

// FIXME：为 Person 添加一个 FullName() 方法，返回 "firstName lastName"
// （两个名字之间用一个空格分隔）。

func TestFullName(t *testing.T) {
	person := Person{firstName: "Maurício", lastName: "Antunes"}
	if got := person.FullName(); got != "Maurício Antunes" {
		t.Errorf(`want "Maurício Antunes", got %q`, got)
	}
}
