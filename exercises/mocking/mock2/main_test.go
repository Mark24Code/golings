// mock2
// stub/fake 返回预设数据，让你可以测试逻辑，包括错误路径。

// I AM NOT DONE
package main_test

import (
	"errors"
	"testing"
)

// Fetcher 按 id 加载用户名。真实实现可能会访问数据库。
type Fetcher interface {
	Fetch(id int) (string, error)
}

// WelcomeMessage 对已知用户返回 "Welcome, <name>!"，或者
// 当 Fetch 返回错误时返回 "Welcome, guest!"。
func WelcomeMessage(f Fetcher, id int) string {
	// FIXME：Fetch 返回一个值和一个错误——处理错误路径，然后格式化名称。
	return ""
}

// fakeFetcher 返回预设结果：已知 id 返回名字，否则返回错误。
type fakeFetcher struct{ names map[int]string }

func (f fakeFetcher) Fetch(id int) (string, error) {
	if name, ok := f.names[id]; ok {
		return name, nil
	}
	return "", errors.New("not found")
}

func TestWelcomeKnownUser(t *testing.T) {
	f := fakeFetcher{names: map[int]string{1: "Go"}}
	if got := WelcomeMessage(f, 1); got != "Welcome, Go!" {
		t.Errorf("want %q, got %q", "Welcome, Go!", got)
	}
}

func TestWelcomeUnknownUser(t *testing.T) {
	f := fakeFetcher{names: map[int]string{}}
	if got := WelcomeMessage(f, 99); got != "Welcome, guest!" {
		t.Errorf("want %q, got %q", "Welcome, guest!", got)
	}
}
