// structs1
// 定义结构体的字段。
//
// 结构体把命名字段组合在一起，每个字段都有自己的类型。

// I AM NOT DONE
package main_test

import "testing"

// FIXME：为 Person 添加 name（string）字段和 age（int）字段。
type Person struct {
}

func TestPerson(t *testing.T) {
	person := Person{name: "John", age: 42}
	if person.name != "John" || person.age != 42 {
		t.Errorf("want name=John age=42, got name=%q age=%d", person.name, person.age)
	}
}
