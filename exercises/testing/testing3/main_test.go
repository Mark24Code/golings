// testing3
// 让测试通过！
//
// greet 是正确的。TestGreetEmpty 检查失败情况，但它是从一个正常路径测试
// 复制来的，期望的与应该发生的情况相反。

// I AM NOT DONE
package main_test

import (
	"errors"
	"testing"
)

var ErrEmptyName = errors.New("empty name")

func greet(name string) (string, error) {
	if name == "" {
		return "", ErrEmptyName
	}
	return "Hello, " + name, nil
}

func TestGreet(t *testing.T) {
	got, err := greet("Ana")
	if err != nil {
		t.Fatalf("greet(%q) error: %v", "Ana", err)
	}
	if want := "Hello, Ana"; got != want {
		t.Errorf("greet(%q) = %q, want %q", "Ana", got, want)
	}
}

func TestGreetEmpty(t *testing.T) {
	_, err := greet("")
	// FIXME：除非 greet 返回 ErrEmptyName，否则这个测试应当失败。
	if err != nil {
		t.Fatalf("greet(%q) error: %v", "", err)
	}
}
