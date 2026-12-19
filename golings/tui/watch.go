package tui

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/fsnotify/fsnotify"
)

// debounce 是 watcher 在触发前等待写入稳定的时长。
// 编辑器很少只保存一次：很多编辑器会在一瞬间对同一文件执行写入、重命名
// 和 chmod，而朴素的 watcher 会为每个事件重新运行练习。
const debounce = 400 * time.Millisecond

// fileChangedMsg 在被监视的练习文件保存后稳定下来时发出。
type fileChangedMsg struct{}

// watchRelevant 报告发生变化的路径是否应触发重新验证。
// 编辑器的交换文件和点文件会不停变动，且永远不会影响运行结果。
func watchRelevant(path string) bool {
	if strings.HasPrefix(filepath.Base(path), ".") {
		return false
	}
	switch filepath.Ext(path) {
	case ".go", ".mod", ".sum", ".work":
		return true
	}
	return false
}

// startWatcher 递归监视 dir，并将防抖后的 fileChangedMsg 推入 ch。
// 返回的 watcher 由调用方负责 Close。
//
// 启动后创建的目录（TUI 打开期间拉取的新练习）会在出现时被纳入监视：
// fsnotify 的监视是按目录的，不会递归，因此每个新目录都必须显式添加。
func startWatcher(dir string, ch chan tea.Msg) (*fsnotify.Watcher, error) {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	addTree(w, dir)

	go func() {
		var timer *time.Timer
		for {
			select {
			case ev, ok := <-w.Events:
				if !ok {
					return
				}
				if ev.Has(fsnotify.Create) {
					if fi, err := os.Stat(ev.Name); err == nil && fi.IsDir() {
						addTree(w, ev.Name)
					}
				}
				if !watchRelevant(ev.Name) {
					continue
				}
				if timer != nil {
					timer.Stop()
				}
				timer = time.AfterFunc(debounce, func() { ch <- fileChangedMsg{} })

			// fsnotify 的 Errors 通道必须持续排空。如果一直不读，它会被填满，
			// 随后库停止投递事件，这会悄无声息地杀死 watch 模式：TUI 还开着，
			// 但不再响应保存。
			case _, ok := <-w.Errors:
				if !ok {
					return
				}
			}
		}
	}()
	return w, nil
}

// addTree 将 dir 及其下方的每个目录添加到 watcher。
func addTree(w *fsnotify.Watcher, dir string) {
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return nil //nolint:nilerr // 无法读取的子树并不致命
		}
		if strings.HasPrefix(d.Name(), ".") && path != dir {
			return filepath.SkipDir
		}
		_ = w.Add(path)
		return nil
	})
}

// waitForChange 阻塞在 ch 上，并把下一个事件转换为 tea.Msg。
func waitForChange(ch chan tea.Msg) tea.Cmd {
	return func() tea.Msg { return <-ch }
}
