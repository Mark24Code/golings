// Package pad 将文本按固定宽度列对齐。
package pad

import "strings"

// Right 用空格把 s 右侧填充到 width。
func Right(s string, width int) string {
	if len(s) >= width {
		return s
	}
	return s + strings.Repeat(" ", width-len(s))
}
