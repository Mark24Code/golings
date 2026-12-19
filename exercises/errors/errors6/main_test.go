// errors6
// errors.Is 会遍历整个包装链：fmt.Errorf("...: %w", err) 把新消息链接到已有
// 错误上，而 errors.Is 无论哨兵位于多少层深处都能找到它。使用 %v 代替 %w 会
// 把错误压平成纯文本并切断链条。

// I AM NOT DONE
package main_test

import (
	"errors"
	"fmt"
	"testing"
)

var ErrNotFound = errors.New("not found")

// openConfig 把 ErrNotFound 包装了三层深。每一层都必须保持原始错误可通过
// errors.Is 触及。
func openConfig() error {
	level1 := fmt.Errorf("read file: %w", ErrNotFound)
	// FIXME：中间层使用了 %v，它把 level1 压平成文本并切断了链条——
	// errors.Is 再也无法触及 ErrNotFound。请用 %w 包装。
	level2 := fmt.Errorf("load config: %v", level1)
	level3 := fmt.Errorf("startup: %w", level2)
	return level3
}

func TestOpenConfig(t *testing.T) {
	err := openConfig()
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("errors.Is should reach ErrNotFound through the wrap chain; got %v", err)
	}
}
