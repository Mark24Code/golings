package tui

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/madhank93/golings/golings/exercises"
)

func TestTopicOf(t *testing.T) {
	if got := topicOf("exercises/errors/errors1/main_test.go"); got != "errors" {
		t.Errorf("got %q, want errors", got)
	}
}

func TestWindowLines(t *testing.T) {
	lines := []string{"a", "b", "c", "d", "e"}
	out := windowLines(lines, 4, 3)
	if n := len(strings.Split(out, "\n")); n != 3 {
		t.Errorf("want 3 windowed lines, got %d", n)
	}
	if !strings.Contains(out, "e") {
		t.Errorf("window around focus should include 'e': %q", out)
	}
}

func TestBuildItemsGroups(t *testing.T) {
	tr, _ := exercises.LoadState(filepath.Join(t.TempDir(), "s.json"))
	exs := []exercises.Exercise{
		{Name: "v1", Path: "exercises/variables/v1/main.go"},
		{Name: "v2", Path: "exercises/variables/v2/main.go"},
		{Name: "f1", Path: "exercises/functions/f1/main.go"},
	}
	items := buildItems(exs, tr)
	// 2 个头部 + 3 个练习
	if len(items) != 5 {
		t.Fatalf("want 5 items, got %d", len(items))
	}
	if !items[0].isHeader || items[0].topic != "variables" || items[0].total != 2 {
		t.Errorf("bad variables header: %+v", items[0])
	}
}

// 构建一个不接触文件系统 watcher 的最小模型
func testModel(t *testing.T) Model {
	t.Helper()
	tr, _ := exercises.LoadState(filepath.Join(t.TempDir(), "s.json"))
	exs := []exercises.Exercise{
		{Name: "v1", Path: "exercises/variables/v1/main.go", Mode: "compile", Hint: "do it"},
		{Name: "f1", Path: "exercises/functions/f1/main.go", Mode: "test", Hint: "fix it", Nudge: "look closer", Stronger: "line 3"},
	}
	m := Model{
		tracker:  tr,
		phase:    phaseMain,
		keys:     defaultKeys(),
		help:     help.New(),
		progress: progress.New(),
		spinner:  spinner.New(),
		output:   viewport.New(0, 0),
		total:    len(exs),
	}
	m.items = buildItems(exs, tr)
	m.cursor = m.firstSelectable()
	return m
}

func TestVerifiedDoneMarksAndStays(t *testing.T) {
	m := testModel(t)
	nm, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m = nm.(Model)

	start := m.current().Name // v1
	nm, _ = m.Update(verifiedMsg{name: start, status: exercises.StatusDone, result: exercises.Result{Out: "ok"}})
	m = nm.(Model)

	if !m.tracker.IsDone(start) {
		t.Errorf("expected %s marked done in tracker", start)
	}
	// 停留在已解出的练习上以便看到结果；用户按 n 进入下一个
	if m.current().Name != start {
		t.Errorf("expected cursor to stay on %s, got %s", start, m.current().Name)
	}
	if m.status != exercises.StatusDone {
		t.Errorf("expected status Done to remain shown")
	}
}

func TestWelcomeDismiss(t *testing.T) {
	m := testModel(t)
	m.phase = phaseWelcome
	nm, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	m = nm.(Model)

	if !strings.Contains(m.View(), "golings") || !strings.Contains(m.View(), "按任意键开始") {
		t.Error("welcome screen missing expected content")
	}
	// 任意非退出键都会关闭欢迎页进入主界面
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	m = nm.(Model)
	if m.phase != phaseMain {
		t.Error("expected welcome to dismiss to main screen")
	}
}

func TestViewAndNavigationNoPanic(t *testing.T) {
	m := testModel(t)

	// 设定布局尺寸
	nm, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m = nm.(Model)
	if m.View() == "" {
		t.Fatal("expected non-empty view")
	}

	// 向下移动并切换提示——不得 panic，且必须继续渲染
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = nm.(Model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'h'}})
	m = nm.(Model)
	if m.hintLevel != 1 {
		t.Error("expected hint toggled on")
	}
	for _, want := range []string{"更强引导：", "答案："} {
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'h'}})
		m = nm.(Model)
		if !strings.Contains(m.detail(), want) {
			t.Errorf("expected %q after another h", want)
		}
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'h'}})
	m = nm.(Model)
	if m.hintLevel != 0 {
		t.Error("expected hints hidden after the last level")
	}
	if !strings.Contains(m.View(), "golings") {
		t.Error("header missing from view")
	}
}

func TestVerifiedIgnoresSupersededRun(t *testing.T) {
	m := testModel(t)
	nm, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m = nm.(Model)
	m.cancel = &cancelBox{}

	name := m.current().Name
	stale := m.cancel.set(func() {}) // 运行 1，随后被取代
	m.cancel.set(func() {})          // 运行 2 是当前有效的那次

	nm, _ = m.Update(verifiedMsg{name: name, gen: stale, status: exercises.StatusFailing,
		result: exercises.Result{Err: "cancelled."}})
	m = nm.(Model)

	if m.hasResult {
		t.Error("expected the superseded run's result to be dropped")
	}

	nm, _ = m.Update(verifiedMsg{name: name, gen: m.cancel.current(), status: exercises.StatusDone,
		result: exercises.Result{Out: "ok"}})
	m = nm.(Model)

	if !m.hasResult || m.status != exercises.StatusDone {
		t.Errorf("expected the live run's result to be shown, got status %v", m.status)
	}
}

func TestMoveToNamedExercise(t *testing.T) {
	m := testModel(t)
	if err := m.MoveTo("f1"); err != nil {
		t.Fatal(err)
	}
	if got := m.current().Name; got != "f1" {
		t.Errorf("cursor on %q, want f1", got)
	}
	if err := m.MoveTo("nope"); !errors.Is(err, exercises.ErrExerciseNotFound) {
		t.Errorf("MoveTo(unknown) = %v, want ErrExerciseNotFound", err)
	}
}
