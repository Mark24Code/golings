// errors1
// 在 Go 中，错误是与结果一起返回的普通值。
// 让 divide 在除数为零时返回错误。

// I AM NOT DONE
package main_test

import (
	"testing"
)

// divide 正常情况下应返回 (商, nil)，当 b == 0 时返回 (0, error)。
func divide(a, b int) (int, error) {
	if b == 0 {
		// FIXME：除数为零是无效的——返回一个非 nil 错误（errors.New）。
		return 0, nil
	}
	return a / b, nil
}

func TestDivideOk(t *testing.T) {
	got, err := divide(10, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != 5 {
		t.Errorf("want 5, got %d", got)
	}
}

func TestDivideByZero(t *testing.T) {
	_, err := divide(1, 0)
	if err == nil {
		t.Errorf("expected an error when dividing by zero")
	}
}
