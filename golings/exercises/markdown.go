package exercises

import "strings"

// StripFences 移除标记为给定 info string 的围栏代码块。
//
// 教学 Markdown 会将每张图携带两份：一个供文档站点渲染为图的 ```mermaid
// 块，以及一个在终端和 GitHub 上都能正确阅读的 ```ascii 块。每个渲染器
// 会丢弃它无法显示的形式。
func StripFences(md, lang string) string {
	var (
		out      []string
		fence    string // 打开当前块的连续反引号，块外为 ""
		skipping bool
	)
	for _, line := range strings.Split(md, "\n") {
		trimmed := strings.TrimSpace(line)

		if fence == "" {
			if ticks := openingFence(trimmed); ticks != "" {
				fence = ticks
				skipping = strings.TrimSpace(strings.TrimPrefix(trimmed, ticks)) == lang
			}
		} else if trimmed == fence {
			if !skipping {
				out = append(out, line)
			}
			fence, skipping = "", false
			continue
		}

		if !skipping {
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n")
}

// openingFence 返回开启围栏块的反引号串，或 ""。
func openingFence(trimmed string) string {
	ticks := len(trimmed) - len(strings.TrimLeft(trimmed, "`"))
	if ticks < 3 {
		return ""
	}
	return trimmed[:ticks]
}
