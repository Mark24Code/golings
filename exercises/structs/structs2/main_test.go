// structs2
// 嵌入一个结构体，而不是添加普通字段。
//
// 嵌入会把内层结构体的字段提升到外层，因此可以
// 直接读取——person.phone 而不是 person.contact.phone。

// I AM NOT DONE
package main_test

import "testing"

// FIXME：创建一个带 phone（string）字段的 ContactDetails 结构体，并将它嵌入
// Person 中——不要直接给 Person 添加 phone 字段。
type Person struct {
	name string
	age  int
}

func TestPhone(t *testing.T) {
	person := Person{
		name:           "John",
		age:            32,
		ContactDetails: ContactDetails{phone: "+01 101 102"},
	}
	if person.phone != "+01 101 102" {
		t.Errorf(`want phone "+01 101 102", got %q`, person.phone)
	}
}
