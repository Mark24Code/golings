package tui

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func TestWatchRelevant(t *testing.T) {
	cases := []struct {
		path string
		want bool
	}{
		{"exercises/variables/variables1/main.go", true},
		{"exercises/errors/errors1/main_test.go", true},
		{"go.mod", true},
		{"go.sum", true},
		{"README.md", false},
		{"exercises/.DS_Store", false},
		{"exercises/variables/.main.go.swp", false},
		{"exercises/variables/variables1", false},
	}
	for _, c := range cases {
		if got := watchRelevant(c.path); got != c.want {
			t.Errorf("watchRelevant(%q) = %v, want %v", c.path, got, c.want)
		}
	}
}

// 一连串写入——编辑器保存时实际做的事情——必须合并成单条消息，
// 否则每次保存都会多次重新运行练习。
func TestWatcherDebouncesBurst(t *testing.T) {
	dir := t.TempDir()
	ch := make(chan tea.Msg, 16)
	w, err := startWatcher(dir, ch)
	if err != nil {
		t.Fatalf("startWatcher: %v", err)
	}
	defer func() { _ = w.Close() }()

	file := filepath.Join(dir, "main.go")
	for range 5 {
		if err := os.WriteFile(file, []byte("package main\n"), 0o600); err != nil {
			t.Fatalf("write: %v", err)
		}
		time.Sleep(20 * time.Millisecond)
	}

	select {
	case <-ch:
	case <-time.After(2 * time.Second):
		t.Fatal("no fileChangedMsg after writes")
	}
	// 不应再有后续消息：这次突发写入是一次逻辑保存。
	select {
	case <-ch:
		t.Fatal("burst produced more than one fileChangedMsg")
	case <-time.After(2 * debounce):
	}
}

// 启动后创建的目录也必须被监视——fsnotify 的监视是按目录的，
// 不会递归。
func TestWatcherPicksUpNewDirs(t *testing.T) {
	dir := t.TempDir()
	ch := make(chan tea.Msg, 16)
	w, err := startWatcher(dir, ch)
	if err != nil {
		t.Fatalf("startWatcher: %v", err)
	}
	defer func() { _ = w.Close() }()

	sub := filepath.Join(dir, "newtopic", "ex1")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	// 等待 Create 事件落地并注册新目录。
	time.Sleep(200 * time.Millisecond)
	drain(ch)

	if err := os.WriteFile(filepath.Join(sub, "main.go"), []byte("package main\n"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	select {
	case <-ch:
	case <-time.After(2 * time.Second):
		t.Fatal("write in a directory created after startup went unnoticed")
	}
}

func drain(ch chan tea.Msg) {
	for {
		select {
		case <-ch:
		default:
			return
		}
	}
}
