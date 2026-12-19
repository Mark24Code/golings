// iter4
// `range` 循环从头到尾驱动一个推式迭代器——你无法暂停一个、推进另一个再恢复。
// iter.Pull 把推式迭代器（iter.Seq）翻转为由你自己调用的 next/stop 对，
// 这正是对两个序列做锁步工作所需要的。

// I AM NOT DONE
package main_test

import (
	"iter"
	"slices"
	"testing"
)

// zip 把 a[i] 与 b[i] 配对，一旦任一序列耗尽就停止。
func zip(a, b iter.Seq[string]) []string {
	var out []string
	for x := range a {
		// FIXME：遍历 b 会在每一轮外层循环时把它从头重新开始，
		// 所以每一对都使用 b 的第一个元素，而且循环永远注意不到
		// b 已耗尽。改为只从 b Pull 一次（next, stop := iter.Pull(b); defer
		// stop()），每个外层元素取一个值。
		for y := range b {
			out = append(out, x+y)
			break
		}
	}
	return out
}

func TestZip(t *testing.T) {
	a := slices.Values([]string{"a", "b", "c"})
	b := slices.Values([]string{"1", "2"})

	got := zip(a, b)
	want := []string{"a1", "b2"}
	if !slices.Equal(got, want) {
		t.Errorf("want %v, got %v", want, got)
	}
}
