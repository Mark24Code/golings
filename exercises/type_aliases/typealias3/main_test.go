// typealias3
// 类型别名（`type MyByte = byte`，注意 = 号）不是新类型——它是
// 同一个类型的第二个名字。值可以互换，无需
// 转换，这与定义类型不同。

// I AM NOT DONE
package main_test

import "testing"

// FIXME：MyByte 应该是 byte 的真正别名——写 `type MyByte = byte`
// （带上 =）。按现在这样写，它是一个独立的定义类型，所以传给
// 下面的 asByte 会导致编译失败。
type MyByte byte

func asByte(b byte) byte { return b }

func TestAlias(t *testing.T) {
	var m MyByte = 65
	// 因为 MyByte 是 byte 的别名，它无需转换就能传给 asByte。
	if asByte(m) != 65 {
		t.Errorf("want 65, got %d", asByte(m))
	}
}
