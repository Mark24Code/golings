// errors3
// 自定义错误类型是任何实现了 error 接口的类型。
// errors.As 提取具体类型的包装错误。
// 实现 ValidationError.Error，让消息由其字段构建。

// I AM NOT DONE
package main_test

import (
	"errors"
	"fmt"
	"testing"
)

// ValidationError 是携带出错字段的自定义错误类型。
type ValidationError struct {
	Field string
}

// Error 实现 error 接口。
func (e *ValidationError) Error() string {
	// FIXME：用 fmt 从字段构建消息。
	return ""
}

func validate(name string) error {
	if name == "" {
		return fmt.Errorf("validate: %w", &ValidationError{Field: "name"})
	}
	return nil
}

func TestValidationErrorAs(t *testing.T) {
	err := validate("")

	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected a *ValidationError, got %v", err)
	}
	if ve.Field != "name" {
		t.Errorf("want field %q, got %q", "name", ve.Field)
	}
	if ve.Error() != "name is required" {
		t.Errorf("want message %q, got %q", "name is required", ve.Error())
	}
}
