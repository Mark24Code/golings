package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// overlay 将 box 叠加在 base 的 (x, y) 位置，返回与原 base 尺寸完全
// 相同的块。
//
// Bubble Tea 没有窗口系统：View 返回一个字符串，任何看起来像弹窗的东西
// 都是这样做出来的——在已渲染的帧上挖个洞再粘贴进去。挖洞必须
// ANSI 感知，因为一行里混合着可打印单元格和不占宽度的转义序列，按
// 字节偏移切片会把颜色序列撕成两半并渗透到屏幕其余部分。
//
// 保持 base 的尺寸是约定：比终端高一行或宽一列的合成结果会换行，
// 而换行的帧会把 header 滚出屏幕。
func overlay(base, box string, x, y int) string {
	baseLines := strings.Split(base, "\n")
	boxLines := strings.Split(box, "\n")
	if len(boxLines) == 0 {
		return base
	}
	baseW := lipgloss.Width(base)
	x = max(x, 0)
	y = max(y, 0)
	boxW := min(lipgloss.Width(box), max(baseW-x, 0))
	if boxW == 0 {
		return base
	}

	for i, line := range boxLines {
		row := y + i
		if row < 0 || row >= len(baseLines) {
			continue
		}
		under := baseLines[row]
		underW := lipgloss.Width(under)

		left := ansi.Truncate(under, x, "")
		if w := lipgloss.Width(left); w < x {
			left += strings.Repeat(" ", x-w)
		}
		var right string
		if underW > x+boxW {
			right = ansi.TruncateLeft(under, x+boxW, "")
		}

		switch w := lipgloss.Width(line); {
		case w < boxW:
			line += strings.Repeat(" ", boxW-w)
		case w > boxW:
			line = ansi.Truncate(line, boxW, "")
		}
		baseLines[row] = left + line + right
	}
	return strings.Join(baseLines, "\n")
}

// center 返回将给定尺寸的盒子放到 w×h 中央所需的左上角坐标，
// 并做夹取，使其永远不会从屏幕外开始。
func center(w, h, boxW, boxH int) (int, int) {
	return max((w-boxW)/2, 0), max((h-boxH)/2, 0)
}

// modal 渲染一个带标题的叠加盒子：提示语、正文，以及用于应答的按键
// 说明。
func modal(title, body, keys string, width int) string {
	inner := max(min(width-6, 72), 24)
	content := titleStyle.Render(title)
	if body != "" {
		content += "\n\n" + lipgloss.NewStyle().Width(inner).Render(body)
	}
	if keys != "" {
		content += "\n\n" + keys
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(cAmber).
		Padding(0, 2).
		Width(inner).
		MaxWidth(inner + 6).
		Render(content)
}
