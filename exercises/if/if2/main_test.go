// if2
// 让我编译通过！
//
// 使用 if/else 将每个输入字符串映射到一个输出。

// I AM NOT DONE
package main_test

import "testing"

func fooIfFizz(fizzish string) string {
	// 当输入是 fizz 时返回 foo
	// 当输入是 fuzz 时返回 bar
	// 当输入既不是 fizz 也不是 fuzz 时返回 baz
	if fizzish == "fizz" {
		return "foo"
	} else {
		return "complete me"
	}
}

func TestFooForFizz(t *testing.T) {
	result := fooIfFizz("fizz")
	if result != "foo" {
		t.Errorf("should be 'foo' but got %s", result)
	}
}

func TestBarForFuzz(t *testing.T) {
	result := fooIfFizz("fuzz")
	if result != "bar" {
		t.Errorf("should be 'bar' but got %s", result)
	}
}

func TestDefaultForBazz(t *testing.T) {
	result := fooIfFizz("random stuff")
	if result != "baz" {
		t.Errorf("should be 'baz' but got %s", result)
	}
}
