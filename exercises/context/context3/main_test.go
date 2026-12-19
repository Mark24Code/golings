// context3
// Context 可以沿调用链向下携带请求作用域的值。
// 从 context 中读出一个值，不存在时回退到默认值。

// I AM NOT DONE
package main_test

import (
	"context"
	"testing"
)

// ctxKey 是 context 键使用的未导出类型，用于避免冲突。
type ctxKey string

const userKey ctxKey = "user"

// userFromContext 返回存储在 userKey 下的用户，没有则返回 "anonymous"。
func userFromContext(ctx context.Context) string {
	// FIXME：把值类型断言为 string（comma-ok）；不存在时回退到默认值。
	return ""
}

func TestUserPresent(t *testing.T) {
	ctx := context.WithValue(context.Background(), userKey, "alice")
	if got := userFromContext(ctx); got != "alice" {
		t.Errorf("want alice, got %q", got)
	}
}

func TestUserAbsent(t *testing.T) {
	if got := userFromContext(context.Background()); got != "anonymous" {
		t.Errorf("want anonymous, got %q", got)
	}
}
