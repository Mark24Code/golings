package tui

import (
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/madhank93/golings/golings/exercises"
)

// editorClosedMsg 在外部编辑器进程退出时发送。
type editorClosedMsg struct{}

// editorCommand 构建在用户编辑器中打开 path 的命令，
// 优先使用 $VISUAL 再是 $EDITOR，最后回退到 vi。
func editorCommand(path string) *exec.Cmd {
	editor := os.Getenv("VISUAL")
	if editor == "" {
		editor = os.Getenv("EDITOR")
	}
	if editor == "" {
		editor = "vi"
	}
	fields := strings.Fields(editor) // 编辑器可能包含参数，例如 "code -w"
	args := append(fields[1:], path)
	return exec.Command(fields[0], args...)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.layout()
		m.refreshOutput()
		return m, nil

	case tea.KeyMsg:
		if m.phase == phaseWelcome {
			if key.Matches(msg, m.keys.Quit) {
				return m, tea.Quit
			}
			m.phase = phaseMain
			m.refreshOutput()
			return m, nil
		}
		return m.handleKey(msg)

	case spinner.TickMsg:
		if m.verifying {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return m, cmd
		}
		return m, nil

	case fileChangedMsg:
		// 任何保存都重新验证当前练习；继续监听。notice
		// 会保留：reset 自己会重写文件，而在这里清空会抹掉它
		// 自己的“重置 X”提示，让学习者来不及看到。
		m.verifying = true
		m.verifyStart = time.Now()
		return m, tea.Batch(waitForChange(m.watchCh), verifyCmd(m.cancel, m.current()), m.spinner.Tick)

	case editorClosedMsg:
		// 从 $EDITOR 返回——重新验证刚刚编辑的练习
		m.verifying = true
		m.verifyStart = time.Now()
		return m, tea.Batch(verifyCmd(m.cancel, m.current()), m.spinner.Tick)

	case tea.MouseMsg:
		// 滚轮滚动指针所在的面板：左侧列表移动
		// 光标，右侧面板滚动其详情 viewport。
		isWheel := msg.Button == tea.MouseButtonWheelUp || msg.Button == tea.MouseButtonWheelDown
		if isWheel && msg.X < m.leftPaneW {
			if msg.Button == tea.MouseButtonWheelUp {
				m.moveCursor(-1)
			} else {
				m.moveCursor(1)
			}
			m.onSelectionChange()
			m.refreshOutput()
			return m, nil
		}
		var cmd tea.Cmd
		m.output, cmd = m.output.Update(msg)
		return m, cmd

	case verifiedMsg:
		return m.handleVerified(msg)
	}

	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// 帮助弹窗接管键盘：它负责滚动，其他任何键
	// 都会关闭它。否则会在盒子后面触发隐藏的操作。
	if m.showHelp {
		switch msg.String() {
		case "up", "k":
			m.helpVP.ScrollUp(1)
		case "down", "j":
			m.helpVP.ScrollDown(1)
		case "pgup", "ctrl+u":
			m.helpVP.HalfPageUp()
		case "pgdown", "ctrl+d":
			m.helpVP.HalfPageDown()
		case "ctrl+c":
			return m, tea.Quit
		default:
			m.showHelp = false
			// 弹窗只重写帧的中间部分而不改写其他内容，因此
			// 差分渲染器在它关闭时可能留下碎片。
			return m, tea.ClearScreen
		}
		return m, nil
	}

	if m.filtering {
		return m.handleFilterKey(msg)
	}

	switch {
	case key.Matches(msg, m.keys.Quit):
		return m, tea.Quit

	case key.Matches(msg, m.keys.Help):
		m.showHelp = true
		m.helpVP.GotoTop()
		return m, tea.ClearScreen

	// 卡死的运行——无限循环、死锁的测试——以前
	// 无法逃脱：唯一的办法是杀掉终端。
	case key.Matches(msg, m.keys.Cancel):
		if m.verifying {
			m.cancel.cancel()
		}
		return m, nil

	case key.Matches(msg, m.keys.Search):
		m.filtering = true
		m.filter = ""
		m.refreshOutput()
		return m, nil

	case key.Matches(msg, m.keys.Up):
		m.moveCursor(-1)
		m.onSelectionChange()
		m.refreshOutput()
		return m, nil

	case key.Matches(msg, m.keys.Down):
		m.moveCursor(1)
		m.onSelectionChange()
		m.refreshOutput()
		return m, nil

	case key.Matches(msg, m.keys.Run):
		m.verifying = true
		m.verifyStart = time.Now()
		m.notice = ""
		return m, tea.Batch(verifyCmd(m.cancel, m.current()), m.spinner.Tick)

	case key.Matches(msg, m.keys.Edit):
		m.notice = ""
		cur := m.current()
		return m, tea.ExecProcess(editorCommand(cur.Path), func(error) tea.Msg {
			return editorClosedMsg{}
		})

	case key.Matches(msg, m.keys.Hint):
		m.hintLevel = (m.hintLevel + 1) % (len(m.current().HintLevels()) + 1)
		m.refreshOutput()
		return m, nil

	case key.Matches(msg, m.keys.Explain):
		m.showNotes = !m.showNotes
		m.refreshOutput()
		if m.showNotes {
			m.output.SetYOffset(m.notesTop) // 将 Learn 部分滚动到可见区域
		}
		return m, nil

	case key.Matches(msg, m.keys.Chapter):
		m.showChapter = !m.showChapter
		m.refreshOutput()
		if m.showChapter {
			m.output.SetYOffset(m.chapterTop)
		}
		return m, nil

	case key.Matches(msg, m.keys.Reset):
		cur := m.current()
		if err := exercises.Reset(cur); err != nil {
			m.notice = "重置失败：" + err.Error()
		} else {
			m.tracker.Unmark(cur.Name)
			_ = m.tracker.Save()
			m.refreshHeaderCounts()
			m.notice = "已将 " + cur.Name + " 重置为初始状态"
		}
		m.hasResult = false
		m.status = exercises.StatusPending
		m.verifying = true
		return m, tea.Batch(verifyCmd(m.cancel, cur), m.spinner.Tick)

	case key.Matches(msg, m.keys.Next):
		m.advance()
		m.onSelectionChange()
		m.verifying = true
		return m, tea.Batch(verifyCmd(m.cancel, m.current()), m.spinner.Tick)
	}

	// 让 viewport 滚动（pgup/pgdn 等）
	var cmd tea.Cmd
	m.output, cmd = m.output.Update(msg)
	return m, cmd
}

// handleFilterKey 驱动列表面板中的增量搜索浮层：
// 输入以缩小范围，↑/↓ 在匹配项间移动，Enter 运行高亮
// 的练习，Esc 取消。
func (m Model) handleFilterKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEsc:
		m.filtering = false
		m.filter = ""
		m.onSelectionChange()
		m.refreshOutput()
		return m, nil

	case tea.KeyEnter:
		m.filtering = false
		m.filter = ""
		m.onSelectionChange()
		m.verifying = true
		return m, tea.Batch(verifyCmd(m.cancel, m.current()), m.spinner.Tick)

	case tea.KeyUp:
		m.moveCursor(-1)
		m.onSelectionChange()
		m.refreshOutput()
		return m, nil

	case tea.KeyDown:
		m.moveCursor(1)
		m.onSelectionChange()
		m.refreshOutput()
		return m, nil

	case tea.KeyBackspace:
		if r := []rune(m.filter); len(r) > 0 {
			m.filter = string(r[:len(r)-1])
		}
		m.snapToFilter()
		m.onSelectionChange()
		m.refreshOutput()
		return m, nil

	case tea.KeyRunes:
		m.filter += string(msg.Runes)
		m.snapToFilter()
		m.onSelectionChange()
		m.refreshOutput()
		return m, nil
	}
	return m, nil
}

func (m Model) handleVerified(msg verifiedMsg) (tea.Model, tea.Cmd) {
	// 忽略过期结果：我们已经导航离开的运行，或已被
	// 更新运行取代的运行（保存和离开编辑器都会
	// 启动一次运行，失败的一方会报告 `cancelled.`）
	if msg.name != m.current().Name || msg.gen != m.cancel.current() {
		return m, nil
	}
	m.verifying = false
	m.status = msg.status
	m.result = msg.result
	m.hasResult = true

	// 成功时记录它并更新图标/进度，但停留在当前
	// 练习，让学习者看到结果。他们按 `n` 进入下一个。
	if msg.status == exercises.StatusDone && !m.tracker.IsDone(msg.name) {
		m.tracker.MarkDone(msg.name, now())
		_ = m.tracker.Save()
		m.refreshHeaderCounts()
	}

	// 每当练习通过——首次或重新运行——自动显示
	// 教学讲解（如果该练习有的话）。
	wasShowing := m.showNotes
	if msg.status == exercises.StatusDone && m.current().Notes() != "" {
		m.showNotes = true
	}

	m.refreshOutput()
	// 只在状态转换时跳转。每次保存都重新验证绝不能把
	// 已经滚动到某处的读者拉回章节顶部。
	if m.showNotes && !wasShowing {
		m.output.SetYOffset(m.notesTop)
	}
	return m, nil
}

// onSelectionChange 在光标移动时重置每个练习的详情状态。
func (m *Model) onSelectionChange() {
	m.hintLevel = 0
	m.showNotes = false
	m.showChapter = false
	m.hasResult = false
	m.notice = ""
	m.result = exercises.Result{}
	m.output.GotoTop()
}
