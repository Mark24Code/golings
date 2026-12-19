// errors5
// errors.Join（Go 1.20）把多个错误打包成一个。errors.Is 随后会匹配合并错误中
// 的任意一个——很适合收集校验失败。

// I AM NOT DONE
package main_test

import (
	"errors"
	"strings"
	"testing"
)

var (
	ErrTooShort = errors.New("too short")
	ErrNoDigit  = errors.New("no digit")
)

// validatePassword 返回一个合并了所有失败规则的单一错误，如果密码合法则返回
// nil。
func validatePassword(p string) error {
	var errs []error
	if len(p) < 8 {
		errs = append(errs, ErrTooShort)
	}
	if !strings.ContainsAny(p, "0123456789") {
		errs = append(errs, ErrNoDigit)
	}
	// FIXME：把收集到的错误合并成一个（errors.Join）。
	return nil
}

func TestValidatePassword(t *testing.T) {
	err := validatePassword("abc") // 两条规则都失败
	if !errors.Is(err, ErrTooShort) {
		t.Error("expected joined error to contain ErrTooShort")
	}
	if !errors.Is(err, ErrNoDigit) {
		t.Error("expected joined error to contain ErrNoDigit")
	}
	if validatePassword("password1") != nil {
		t.Error("a valid password should return nil")
	}
}
