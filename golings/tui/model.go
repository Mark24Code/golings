package tui

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/madhank93/golings/golings/exercises"
)

// cFooter 是键盘栏在浅色/深色下都可读的前景色。
var cFooter = lipgloss.AdaptiveColor{Light: "#24292f", Dark: "#c9d1d9"}

// phase 表示 TUI 当前显示的屏幕。
type phase int

const (
	phaseWelcome phase = iota
	phaseMain
)

// item 是左侧面板中的一行：要么是主题头部，要么是一个练习。
type item struct {
	isHeader    bool
	topic       string
	done, total int // 仅头部使用
	ex          exercises.Exercise
}

// Model 是 golings TUI 的 Bubble Tea 模型。
type Model struct {
	infoFile string
	tracker  *exercises.Tracker
	watchCh  chan tea.Msg
	watcher  *fsnotify.Watcher
	cancel   *cancelBox

	phase phase

	items  []item
	cursor int // items 中的索引；始终指向练习行

	// 当前选中练习的详情
	status      exercises.Status
	result      exercises.Result
	verifying   bool
	hasResult   bool
	hintLevel   int  // 已揭示的分级提示数；每次按 Hint 键多显示一条，再多按则隐藏
	showNotes   bool // 教学讲解：通过时自动显示，用 Explain 键切换
	showChapter bool // 主题级 chapter：同一主题下每个练习共享一份文档
	notesTop    int  // Learn 部分在 viewport 中起始的行号，以便滚动到那里
	chapterTop  int  // 同上，用于它下方的 chapter 部分

	keys     keyMap
	help     help.Model
	progress progress.Model
	spinner  spinner.Model
	output   viewport.Model

	filtering bool   // 在列表面板中输入搜索查询
	filter    string // 当前搜索查询

	// showHelp 打开帮助弹窗。它合成在帧上方而不是替换某个面板，
	// 这样你正在阅读的练习仍然可见。
	showHelp bool
	helpVP   viewport.Model

	// verifyStart 是当前运行的开始时间，用于计时。没有它，一个耗时
	// 十二秒的测试和一个已经卡死的测试看起来一模一样。
	verifyStart time.Time

	total     int
	width     int
	height    int
	leftPaneW int // 左侧列表面板的外宽度；用于划分鼠标滚轮目标

	notice string // 瞬态消息（例如 reset 之后）
}

// matchesFilter 报告练习是否匹配当前搜索查询
// （对名称或主题做不区分大小写的子串匹配）。空查询匹配全部。
func (m Model) matchesFilter(ex exercises.Exercise) bool {
	if m.filter == "" {
		return true
	}
	q := strings.ToLower(m.filter)
	return strings.Contains(strings.ToLower(ex.Name), q) ||
		strings.Contains(strings.ToLower(topicOf(ex.Path)), q)
}

// snapToFilter 让光标停留在匹配查询的行上；如果当前行
// 不再匹配，就跳到第一个匹配的练习。
func (m *Model) snapToFilter() {
	if m.cursor >= 0 && m.cursor < len(m.items) &&
		!m.items[m.cursor].isHeader && m.matchesFilter(m.items[m.cursor].ex) {
		return
	}
	for i, it := range m.items {
		if it.isHeader {
			continue
		}
		if m.matchesFilter(it.ex) {
			m.cursor = i
			return
		}
	}
}

// New 构建模型、加载练习和已保存的进度，并启动文件监视
// goroutine。
func New(infoFile string) (Model, error) {
	exs, err := exercises.List(infoFile)
	if err != nil {
		return Model{}, err
	}
	tracker, err := exercises.LoadState(exercises.StateFile)
	if err != nil {
		return Model{}, err
	}

	// info.toml 中的练习路径相对于该文件所在目录，
	// 因此把监视锚定在那里，而不是进程的工作目录。
	ch := make(chan tea.Msg)
	watcher, err := startWatcher(filepath.Join(filepath.Dir(infoFile), "exercises"), ch)
	if err != nil {
		return Model{}, err
	}

	sp := spinner.New()
	sp.Spinner = spinner.Dot

	h := help.New()
	h.Styles.ShortKey = lipgloss.NewStyle().Foreground(cTeal).Bold(true)
	h.Styles.ShortDesc = lipgloss.NewStyle().Foreground(cFooter)
	h.Styles.ShortSeparator = lipgloss.NewStyle().Foreground(cDim)

	m := Model{
		infoFile: infoFile,
		tracker:  tracker,
		watchCh:  ch,
		watcher:  watcher,
		cancel:   &cancelBox{},
		keys:     defaultKeys(),
		help:     h,
		progress: progress.New(progress.WithDefaultGradient(), progress.WithoutPercentage()),
		spinner:  sp,
		output:   viewport.New(0, 0),
		total:    len(exs),
	}
	m.items = buildItems(exs, tracker)
	m.cursor = m.firstSelectable()
	m.moveToFirstPending()
	return m, nil
}

// Close 释放文件监视器。在零值 Model 上调用也安全。
func (m Model) Close() {
	if m.watcher != nil {
		_ = m.watcher.Close()
	}
}

// Init 启动 watcher 监听、旋转指示器，并验证当前项。
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		waitForChange(m.watchCh),
		m.spinner.Tick,
		verifyCmd(m.cancel, m.current()),
	)
}

// buildItems 将练习扁平化为主题头部 + 练习行。
func buildItems(exs []exercises.Exercise, tracker *exercises.Tracker) []item {
	var items []item
	lastTopic := ""
	var headerIdx int
	for _, ex := range exs {
		topic := topicOf(ex.Path)
		if topic != lastTopic {
			items = append(items, item{isHeader: true, topic: topic})
			headerIdx = len(items) - 1
			lastTopic = topic
		}
		items = append(items, item{ex: ex})
		items[headerIdx].total++
		if tracker.IsDone(ex.Name) {
			items[headerIdx].done++
		}
	}
	return items
}

// current 返回光标下的练习。
func (m Model) current() exercises.Exercise {
	if m.cursor >= 0 && m.cursor < len(m.items) && !m.items[m.cursor].isHeader {
		return m.items[m.cursor].ex
	}
	return exercises.Exercise{}
}

func (m Model) firstSelectable() int {
	for i, it := range m.items {
		if !it.isHeader {
			return i
		}
	}
	return 0
}

// moveToFirstPending 将光标定位到第一个尚未完成的练习。
func (m *Model) moveToFirstPending() {
	for i, it := range m.items {
		if it.isHeader {
			continue
		}
		if !m.tracker.IsDone(it.ex.Name) {
			m.cursor = i
			return
		}
	}
}

// MoveTo 将光标放在指定名称的练习上，使 TUI 打开时停在它上面，
// 而不是第一个待完成的练习。
func (m *Model) MoveTo(name string) error {
	for i, it := range m.items {
		if !it.isHeader && it.ex.Name == name {
			m.cursor = i
			return nil
		}
	}
	return fmt.Errorf("%w: %s", exercises.ErrExerciseNotFound, name)
}

// moveCursor 向前/向后移动到下一个练习行，跳过头部
// （以及在过滤时跳过不匹配查询的行）。
func (m *Model) moveCursor(delta int) {
	i := m.cursor
	for {
		i += delta
		if i < 0 || i >= len(m.items) {
			return // 超出范围；保持当前
		}
		if m.items[i].isHeader {
			continue
		}
		if m.filtering && !m.matchesFilter(m.items[i].ex) {
			continue
		}
		m.cursor = i
		return
	}
}

// advance 移动到光标之后的下一个未完成练习。
func (m *Model) advance() {
	for i := m.cursor + 1; i < len(m.items); i++ {
		if m.items[i].isHeader {
			continue
		}
		if !m.tracker.IsDone(m.items[i].ex.Name) {
			m.cursor = i
			return
		}
	}
}

// refreshHeaderCounts 根据 tracker 重新计算每个主题的完成数。
func (m *Model) refreshHeaderCounts() {
	var hdr int
	for i := range m.items {
		if m.items[i].isHeader {
			m.items[i].done = 0
			hdr = i
			continue
		}
		if m.tracker.IsDone(m.items[i].ex.Name) {
			m.items[hdr].done++
		}
	}
}

// verifiedMsg 携带验证练习的结果。
type verifiedMsg struct {
	name   string
	gen    int // 产生此结果的运行代号；过期结果会被丢弃
	status exercises.Status
	result exercises.Result
}

// cancelBox 保存在途验证的取消函数。它是 Model 上的
// 指针字段，这样值类型模型的每个副本——以及运行验证的 goroutine——
// 共享同一个盒子。
type cancelBox struct {
	mu  sync.Mutex
	fn  context.CancelFunc
	gen int // 每次启动运行时递增，以便将结果与运行匹配
}

// set 安装 fn，取消它取代的任何运行，并返回正在开始的
// 运行的代号。
func (b *cancelBox) set(fn context.CancelFunc) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.fn != nil {
		b.fn()
	}
	b.fn = fn
	b.gen++
	return b.gen
}

// current 是已启动的最新运行的代号。nil 盒子——测试中使用的
// 零值——报告 0。
func (b *cancelBox) current() int {
	if b == nil {
		return 0
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.gen
}

// cancel 停止在途运行（如果有）。
func (b *cancelBox) cancel() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.fn != nil {
		b.fn()
		b.fn = nil
	}
}

// verifyCmd 在 UI 线程之外运行带门控的验证，带超时，
// 并注册到 box，以便 `esc` 可以放弃卡死的运行。
func verifyCmd(box *cancelBox, e exercises.Exercise) tea.Cmd {
	if e.Name == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), exercises.DefaultTimeout)
	gen := box.set(cancel)
	return func() tea.Msg {
		st, res := e.VerifyContext(ctx)
		cancel()
		return verifiedMsg{name: e.Name, gen: gen, status: st, result: res}
	}
}

func now() time.Time { return time.Now() }
