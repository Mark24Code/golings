// errors2
// 用 %w 包装错误可以让原始错误仍能通过 errors.Is 触及。
// 让 lookup 包装 ErrNotFound 哨兵。

// I AM NOT DONE
package main_test

import (
	"errors"
	"fmt"
	"testing"
)

// ErrNotFound 是调用者可以用 errors.Is 测试的哨兵错误。
var ErrNotFound = errors.New("not found")

// 当 id 为空时，lookup 返回一个包装了 ErrNotFound 的错误。
func lookup(id string) error {
	if id == "" {
		// FIXME：用 %w 动词包装哨兵，让 errors.Is 能够匹配它。
		return fmt.Errorf("lookup failed")
	}
	return nil
}

func TestLookupWrapsSentinel(t *testing.T) {
	err := lookup("")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected the error to wrap ErrNotFound, got %v", err)
	}
}

func TestLookupOk(t *testing.T) {
	if err := lookup("abc"); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}
