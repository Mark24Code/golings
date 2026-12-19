// applied1 — sort.Interface
// 实现 sort.Interface（Len、Less、Swap）可以让 sort.Sort 对任意类型排序。
// 已提供 Len；请添加 Less 和 Swap。

// I AM NOT DONE
package main_test

import (
	"sort"
	"testing"
)

type Person struct {
	Name string
	Age  int
}

// ByAge 按 Age 升序对 Person 切片排序。
type ByAge []Person

func (a ByAge) Len() int { return len(a) }

// FIXME：实现 Less（比较年龄）和 Swap（交换元素）。

func TestSortByAge(t *testing.T) {
	people := ByAge{
		{"Alice", 30},
		{"Bob", 25},
		{"Carol", 35},
	}
	sort.Sort(people)

	if people[0].Name != "Bob" || people[1].Name != "Alice" || people[2].Name != "Carol" {
		t.Errorf("not sorted by age: %v", people)
	}
}
