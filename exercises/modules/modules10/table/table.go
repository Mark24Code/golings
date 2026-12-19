// Package table 将行渲染为对齐的列。
package table

import "example.com/pad"

// Row 渲染两个单元格，第一个填充到 width 宽度。
func Row(label, value string, width int) string {
	return pad.Right(label, width) + value
}
