package tui

import _ "embed"

// helpText 是 `?` 弹出帮助。它放在文件里而不是字符串字面量中，
// 因为它是充满反引号的 Markdown，而 Go 原始字符串无法包含
// 反引号。
//
//go:embed help.md
var helpText string
