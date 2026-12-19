package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func press(t *testing.T, m Model, r rune) Model {
	t.Helper()
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	return nm.(Model)
}

// 每个主题只有一份 chapter 文档。如果把它和每个练习的讲解一起显示，
// 六个 variables 练习下会重复展示同样的页面，因此它被放在独立的按键后面。
func TestChapterIsNotPartOfTheWalkthrough(t *testing.T) {
	m := notesModel(t)
	nm, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m = nm.(Model)

	m = press(t, m, 'x')
	if !m.showNotes || m.showChapter {
		t.Fatalf("x should open the note alone: notes=%v chapter=%v", m.showNotes, m.showChapter)
	}
	withNote := m.output.TotalLineCount()

	m = press(t, m, 'c')
	if !m.showChapter {
		t.Fatal("c should open the chapter")
	}
	if m.output.TotalLineCount() <= withNote {
		t.Error("opening the chapter added nothing to the pane")
	}
	if m.output.YOffset != m.chapterTop {
		t.Errorf("opening the chapter should scroll to it: want %d, got %d", m.chapterTop, m.output.YOffset)
	}

	m = press(t, m, 'c')
	if m.showChapter {
		t.Error("c should toggle the chapter back off")
	}

	// 移动到另一个练习时从干净状态开始。
	m = press(t, m, 'c')
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = nm.(Model)
	if m.showChapter || m.showNotes {
		t.Errorf("selection change should reset the panes: notes=%v chapter=%v", m.showNotes, m.showChapter)
	}
}

// header 中的按键提示行是手写的，因此可能与绑定出现偏差。
func TestHeaderKeyLineMentionsBothKeys(t *testing.T) {
	m := notesModel(t)
	nm, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	m = nm.(Model)
	v := m.View()
	for _, want := range []string{"x 讲解", "c 章节"} {
		if !strings.Contains(v, want) {
			t.Errorf("header key line is missing %q", want)
		}
	}
}
