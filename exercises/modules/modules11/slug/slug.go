// Package slug 将标题转换为 URL 安全的标识符。
package slug

import "strings"

// Make 将 title 转为小写并用连字符连接各个单词。
func Make(title string) string {
	return strings.Join(strings.Fields(strings.ToLower(title)), "-")
}
