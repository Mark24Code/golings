package tui

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"
	"github.com/madhank93/golings/golings/exercises"
)

// 自适应颜色，使 UI 在浅色和深色终端上都清晰可读。
var (
	cBlue  = lipgloss.AdaptiveColor{Light: "#0550ae", Dark: "#79c0ff"}
	cLink  = lipgloss.AdaptiveColor{Light: "#0969da", Dark: "#58a6ff"}
	cGreen = lipgloss.AdaptiveColor{Light: "#1a7f37", Dark: "#3fb950"}
	cRed   = lipgloss.AdaptiveColor{Light: "#cf222e", Dark: "#f85149"}
	cAmber = lipgloss.AdaptiveColor{Light: "#9a6700", Dark: "#d29922"}
	cTeal  = lipgloss.AdaptiveColor{Light: "#0e7490", Dark: "#39c5cf"}
	cDim   = lipgloss.AdaptiveColor{Light: "#6e7781", Dark: "#8b949e"}
)

var (
	topicStyle    = lipgloss.NewStyle().Bold(true).Foreground(cBlue)
	selectedStyle = lipgloss.NewStyle().Bold(true).Reverse(true) // 反转前景/背景——在任何主题上都可读
	doneStyle     = lipgloss.NewStyle().Foreground(cGreen)
	failStyle     = lipgloss.NewStyle().Foreground(cRed)
	lintStyle     = lipgloss.NewStyle().Foreground(cAmber)
	passStyle     = lipgloss.NewStyle().Foreground(cTeal)
	dimStyle      = lipgloss.NewStyle().Foreground(cDim)
	titleStyle    = lipgloss.NewStyle().Bold(true)
	noticeStyle   = lipgloss.NewStyle().Foreground(cAmber)
	paneStyle     = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1)

	// 小节标题样式（带标签、有颜色）
	secDescStyle  = lipgloss.NewStyle().Bold(true).Foreground(cBlue)
	secErrStyle   = lipgloss.NewStyle().Bold(true).Foreground(cRed)
	secOkStyle    = lipgloss.NewStyle().Bold(true).Foreground(cGreen)
	secWarnStyle  = lipgloss.NewStyle().Bold(true).Foreground(cAmber)
	secHintStyle  = lipgloss.NewStyle().Bold(true).Foreground(cTeal)
	secLearnStyle = lipgloss.NewStyle().Bold(true).Foreground(cGreen)
	secOutStyle   = lipgloss.NewStyle().Bold(true).Foreground(cDim)
	searchStyle   = lipgloss.NewStyle().Bold(true).Foreground(cAmber)
)

// topicOf 从练习路径中提取主题目录。
func topicOf(path string) string {
	parts := strings.Split(path, "/")
	if len(parts) >= 2 {
		return parts[1]
	}
	return path
}

func (m *Model) layout() {
	headerH, footerH := 3, 2
	bodyH := m.height - headerH - footerH
	if bodyH < 3 {
		bodyH = 3
	}
	leftW := m.width * 4 / 10
	if leftW < 28 {
		leftW = 28
	}
	// 帮助弹窗占帧的四分之三，减去边框和内边距。
	m.helpVP.Width = max(min(m.width*3/4-6, 72), 24)
	m.helpVP.Height = max(min(m.height-10, 24), 5)
	m.helpVP.SetContent(renderMarkdown(helpText, m.helpVP.Width))

	m.leftPaneW = leftW + 4       // 左右两侧边框+内边距；用于划分鼠标滚轮命中测试
	rightW := m.width - leftW - 6 // 边框 + 内边距
	if rightW < 20 {
		rightW = 20
	}
	m.output.Width = rightW
	m.output.Height = bodyH - 3 // 在右侧面板内留出一行标题
	// 在 header 行上给标题 + "n/N (p%)  🔥 streak N" 留空间
	m.progress.Width = max(10, m.width-46)
}

func (m Model) View() string {
	if m.width == 0 {
		return "加载中…"
	}
	if m.phase == phaseWelcome {
		return m.welcome()
	}
	frame := strings.Join([]string{
		m.header(),
		m.body(),
		m.footer(),
	}, "\n")

	if box := m.popup(); box != "" {
		x, y := center(m.width, len(strings.Split(frame, "\n")), lipgloss.Width(box), lipgloss.Height(box))
		frame = overlay(frame, box, x, y)
	}
	return frame
}

// popup 返回要合成到帧上方的弹窗，没有时返回 ""。
func (m Model) popup() string {
	if !m.showHelp {
		return ""
	}
	return modal("帮助", m.helpVP.View(),
		keyLine("↑↓", "滚动")+dimStyle.Render(" · ")+keyLine("任意键", "关闭"), m.width*3/4)
}

// keyLine 为弹窗底部渲染一组按键/描述。
func keyLine(k, desc string) string {
	return lipgloss.NewStyle().Bold(true).Foreground(cTeal).Render(k) + " " + dimStyle.Render(desc)
}

var (
	linkStyle  = lipgloss.NewStyle().Foreground(cLink).Underline(true)
	labelStyle = lipgloss.NewStyle().Foreground(cDim).Width(12)
	markStyle  = lipgloss.NewStyle().Foreground(cAmber)
	boxStyle   = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).
			BorderForeground(cTeal).Padding(1, 3)
)

// welcome 渲染主视图之前显示的启动画面。
func (m Model) welcome() string {
	title := titleStyle.Foreground(cTeal).Render("🐹  golings")
	tagline := dimStyle.Render("用 rustlings 的方式学 Go —— 149 个练习，基础 → 进阶")

	meta := lipgloss.JoinVertical(lipgloss.Left,
		labelStyle.Render("仓库")+linkStyle.Render("https://github.com/madhank93/golings"),
		labelStyle.Render("网站")+linkStyle.Render("https://golings.madhan.app"),
		labelStyle.Render("维护者")+"Madhan Kumaravelu  "+dimStyle.Render("(@madhank93)"),
	)

	how := lipgloss.JoinVertical(lipgloss.Left,
		titleStyle.Render("使用方式"),
		"  • 打开高亮练习的文件，让它编译通过/测试通过",
		"  • 认为完成后移除 "+markStyle.Render("// I AM NOT DONE")+" 标记",
		"  • 保存——golings 会自动运行；"+titleStyle.Render("测试和 golangci-lint")+" 都必须通过",
		"  • 按 n 移动到下一个练习",
	)

	keys := dimStyle.Render("按键   ↑↓/jk 移动 · ⏎ 运行 · esc 取消 · e 编辑 · h 提示 · x 讲解 · c 章节 · r 重置 · n 下一个 · q 退出")
	cta := markStyle.Render("按任意键开始 →")

	content := lipgloss.JoinVertical(lipgloss.Left,
		title, tagline, "", meta, "", how, "", keys, "", cta,
	)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, boxStyle.Render(content))
}

func (m Model) header() string {
	done := m.tracker.DoneCount()
	ratio := 0.0
	if m.total > 0 {
		ratio = float64(done) / float64(m.total)
	}
	bar := m.progress.ViewAs(ratio)
	stats := fmt.Sprintf(" %d/%d (%.0f%%)   🔥 连续 %d 天", done, m.total, ratio*100, m.tracker.Streak())
	return titleStyle.Render("golings") + "  " + bar + stats
}

func (m Model) body() string {
	headerH, footerH := 3, 2
	bodyH := m.height - headerH - footerH
	if bodyH < 3 {
		bodyH = 3
	}
	leftW := m.width * 4 / 10
	if leftW < 28 {
		leftW = 28
	}

	left := paneStyle.Width(leftW).Height(bodyH).Render(m.list(bodyH))
	right := paneStyle.Width(m.output.Width).Height(bodyH).Render(m.rightPane())
	return lipgloss.JoinHorizontal(lipgloss.Top, left, right)
}

// list 渲染光标周围带窗口的主题/练习列表。过滤时
// 它折叠为带搜索提示的扁平、按查询收窄的列表。
func (m Model) list(height int) string {
	if m.filtering {
		return m.filteredList(height)
	}

	var lines []string
	cursorLine := 0
	for i, it := range m.items {
		if it.isHeader {
			lines = append(lines, topicStyle.Render(fmt.Sprintf("%s (%d/%d)", it.topic, it.done, it.total)))
			continue
		}
		row := "  " + m.glyph(it.ex) + " " + it.ex.Name
		if i == m.cursor {
			cursorLine = len(lines)
			row = selectedStyle.Render("→ " + m.glyph(it.ex) + " " + it.ex.Name)
		}
		lines = append(lines, row)
	}
	return windowLines(lines, cursorLine, height)
}

// filteredList 渲染搜索提示及仅匹配的练习，
// 每个练习前缀其主题，使扁平化的行保持明确。
func (m Model) filteredList(height int) string {
	lines := []string{searchStyle.Render("/") + m.filter + "▌", ""}
	cursorLine := 0
	matches := 0
	for i, it := range m.items {
		if it.isHeader || !m.matchesFilter(it.ex) {
			continue
		}
		matches++
		if i == m.cursor {
			cursorLine = len(lines)
			lines = append(lines, selectedStyle.Render("→ "+m.glyph(it.ex)+" "+it.ex.Name))
			continue
		}
		label := dimStyle.Render(topicOf(it.ex.Path)+"/") + it.ex.Name
		lines = append(lines, "  "+m.glyph(it.ex)+" "+label)
	}
	if matches == 0 {
		lines = append(lines, dimStyle.Render("  无匹配项"))
	}
	return windowLines(lines, cursorLine, height)
}

// glyph 返回练习行的彩色状态标记（开销小，不运行）。
func (m Model) glyph(ex exercises.Exercise) string {
	switch {
	case m.tracker.IsDone(ex.Name):
		return doneStyle.Render("✓")
	case ex.State() == exercises.Done: // 标记已移除但尚未验证完成
		return lintStyle.Render("●")
	default:
		return dimStyle.Render("○")
	}
}

func (m Model) rightPane() string {
	ex := m.current()
	title := titleStyle.Render(ex.Name) + dimStyle.Render(" ["+ex.Mode+"] ") + m.badge()
	notice := ""
	if m.notice != "" {
		notice = "\n" + noticeStyle.Render(m.notice)
	}
	return title + notice + "\n" + m.output.View()
}

// elapsed 格式化运行的墙钟时间。秒数很重要：没有时钟，
// 一个耗时十二秒的测试套件和一个已卡死的测试看起来一样。
func elapsed(d time.Duration) string {
	s := int(d.Seconds())
	if s < 60 {
		return fmt.Sprintf("%ds", s)
	}
	return fmt.Sprintf("%dm%02ds", s/60, s%60)
}

func (m Model) badge() string {
	if m.verifying {
		return m.spinner.View() + " 运行中 " + dimStyle.Render(elapsed(time.Since(m.verifyStart)))
	}
	if !m.hasResult {
		return dimStyle.Render("未运行")
	}
	switch m.status {
	case exercises.StatusDone:
		return doneStyle.Render("✓ 已完成")
	case exercises.StatusLintFail:
		return lintStyle.Render("⚠ lint")
	case exercises.StatusFailing:
		return failStyle.Render("● 失败")
	case exercises.StatusPending:
		return passStyle.Render("◐ 移除标记")
	default:
		return dimStyle.Render("○ 待完成")
	}
}

// section 渲染一个带颜色的 "Label:" 标题及其正文。
func section(header, body string) string {
	body = strings.TrimRight(body, "\n")
	if body == "" {
		return header
	}
	return header + "\n" + body
}

// detail 是右侧面板可滚动的内容：一个 Description 块外加
// 带标签的 Hint / Error / Output 块，全部软换行（绝不截断）。
func (m Model) detail() string {
	var parts []string

	if d := m.current().Description(); d != "" {
		parts = append(parts, section(secDescStyle.Render("描述："), d))
	}

	if m.hintLevel > 0 {
		levels := m.current().HintLevels()
		for _, l := range levels[:m.hintLevel] {
			parts = append(parts, section(secHintStyle.Render(l.Label+"："), l.Text))
		}
		if m.hintLevel < len(levels) {
			parts = append(parts, dimStyle.Render("再按一次 h 查看更多提示。"))
		}
		return strings.Join(parts, "\n\n")
	}

	switch {
	case !m.hasResult:
		parts = append(parts, dimStyle.Render("按 ⏎ 运行此练习（或者直接编辑文件并保存）。"))
	case m.status == exercises.StatusFailing:
		parts = append(parts, section(secErrStyle.Render("状态："), "无法编译或测试失败。"))
		if e := strings.TrimSpace(m.result.Err); e != "" {
			parts = append(parts, section(secErrStyle.Render("错误："), e))
		}
	case m.status == exercises.StatusPending:
		parts = append(parts, section(secOkStyle.Render("状态："), "编译和测试都通过——移除 '// I AM NOT DONE' 标记即可完成。"))
	case m.status == exercises.StatusLintFail:
		parts = append(parts, section(secWarnStyle.Render("状态："), "存在 lint 问题——修复后即可完成练习。"))
	case m.status == exercises.StatusDone:
		parts = append(parts, section(secOkStyle.Render("状态："), "已通过且 lint 干净！按 n 进入下一个练习。"))
	}

	// 程序/工具输出作为单独带标签的小节，绝不粘在状态上。
	if m.hasResult {
		if out := strings.TrimSpace(m.result.Out); out != "" {
			parts = append(parts, section(secOutStyle.Render("输出："), out))
		}
	}

	// Notes 在 refreshOutput 中追加，这样它们的 markdown 可以由
	// glamour 渲染，而不会被纯文本宽度换行破坏 ANSI。

	return strings.Join(parts, "\n\n")
}

func (m Model) footer() string {
	return m.help.View(m.keys)
}

// refreshOutput 设置右侧面板 viewport 的内容，按其宽度软换行，
// 避免长的编译器/测试输出被裁剪。教学笔记追加在最后，
// 并通过 glamour 渲染为 markdown（代码块、粗体、行内代码）。
func (m *Model) refreshOutput() {
	w := m.output.Width
	if w < 1 {
		w = 80
	}
	body := lipgloss.NewStyle().Width(w).Render(m.detail())

	// Learn 部分足够长（先是笔记，再是整个主题 chapter），因此
	// viewport 会滚动到它的开头而不是底部。
	m.notesTop = strings.Count(body, "\n") + 2

	// Mermaid 图用于文档站点；终端阅读同一 markdown 中
	// 并列携带的 ascii 版本。
	if m.showNotes {
		if md := m.current().Notes(); md != "" {
			body += "\n\n" + secLearnStyle.Render("讲解：") + "\n" +
				renderMarkdown(exercises.StripFences(md, "mermaid"), w)
		}
	}
	// chapter 是每个主题一份文档，该主题下每个练习共享，因此
	// 它保留在自己的按键后面，而不是在每个讲解下重复。
	m.chapterTop = strings.Count(body, "\n") + 2
	if m.showChapter {
		if md := m.current().Chapter(); md != "" {
			body += "\n\n" + secLearnStyle.Render("章节：") + "\n" +
				renderMarkdown(exercises.StripFences(md, "mermaid"), w)
		}
	}
	m.output.SetContent(body)
}

// Markdown 渲染器按换行宽度缓存并复用。我们选择固定
// 样式（绝不使用 glamour 的 WithAutoStyle），这样渲染时不会向终端
// 发出背景查询——该查询可能阻塞并在 alt-screen 中喷出杂散字节。
// 如有需要，用 GLAMOUR_STYLE=light 覆盖。
var (
	mdMu        sync.Mutex
	mdRenderers = map[int]*glamour.TermRenderer{}
)

func mdStyleName() string {
	if s := os.Getenv("GLAMOUR_STYLE"); s != "" {
		return s
	}
	return "dark"
}

// renderMarkdown 将 notes.md 转换为带样式的终端输出，
// 如果 glamour 无法渲染则回退到原始文本。
func renderMarkdown(md string, width int) string {
	mdMu.Lock()
	r, ok := mdRenderers[width]
	if !ok {
		// glamour 会添加自己的左边距并填充到换行宽度；viewport
		// 会裁剪（不换行），因此换行宽度略小于面板宽度。
		wrap := width - 2
		if wrap < 20 {
			wrap = 20
		}
		var err error
		r, err = glamour.NewTermRenderer(
			glamour.WithStandardStyle(mdStyleName()),
			glamour.WithWordWrap(wrap),
		)
		if err != nil {
			mdMu.Unlock()
			return md
		}
		mdRenderers[width] = r
	}
	mdMu.Unlock()

	out, err := r.Render(md)
	if err != nil {
		return md
	}
	return strings.TrimRight(out, "\n")
}

// windowLines 返回最多 height 行，以 focus 行为中心。
func windowLines(lines []string, focus, height int) string {
	if len(lines) <= height {
		return strings.Join(lines, "\n")
	}
	start := focus - height/2
	if start < 0 {
		start = 0
	}
	if start+height > len(lines) {
		start = len(lines) - height
	}
	return strings.Join(lines[start:start+height], "\n")
}
