package exercises

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// genericComment 匹配那些不含描述性的样板头部行。
var genericComment = regexp.MustCompile(`(?i)^(make( me compile| the tests? pass|.*pass)|让我编译通过[！!]?|让测试通过[！!]?)`)

// mdLink 将 Markdown 链接 [text](url) 转为纯文本。
var mdLink = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)

// Description 返回练习的完整头部注释：代码上方每一行有意义的
// 注释，折行的内容以空格连接，空注释行保留为段落分隔。没有有用内容时
// 返回 ""。
func (e Exercise) Description() string {
	// info.toml 中显式指定的 desc 优先（具体且不剧透的一句话）。
	if strings.TrimSpace(e.Desc) != "" {
		return strings.TrimSpace(e.Desc)
	}

	data, err := os.ReadFile(e.Path)
	if err != nil {
		return ""
	}
	var paras []string
	var cur []string
	flush := func() {
		if len(cur) > 0 {
			paras = append(paras, strings.Join(cur, " "))
			cur = nil
		}
	}
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "//") {
			if trimmed == "" {
				continue // 允许头部上方/内部存在空行
			}
			break // 遇到代码；停止
		}
		c := strings.TrimSpace(strings.TrimPrefix(trimmed, "//"))
		if c == "" {
			flush() // 空注释行 = 段落分隔
			continue
		}
		if sameIdent(c, e.Name) || notDoneRegex.MatchString(line) || genericComment.MatchString(c) {
			continue
		}
		cur = append(cur, mdLink.ReplaceAllString(c, "$1"))
	}
	flush()
	if len(paras) > 0 {
		return strings.Join(paras, "\n\n")
	}
	// 标准练习常常只有“让我编译通过！”头部；退回到
	// 主题 README 的第一句话，让每个练习都能显示一些内容。
	return topicSummary(e.Path)
}

// sameIdent 报告两个字符串是否命名同一个练习——忽略大小写
// 和分隔符，因此像 "// anonymous functions1" 这样的可读标题行会被
// 识别为练习 "anonymous_functions1" 的头部（并跳过），
// 而像 "morefn1 — recursion" 这样的描述性标题则不会。
func sameIdent(a, b string) bool {
	norm := func(s string) string {
		var sb strings.Builder
		for _, r := range strings.ToLower(s) {
			if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
				sb.WriteRune(r)
			}
		}
		return sb.String()
	}
	return norm(a) == norm(b)
}

// topicSummary 返回主题 README 的第一句话，或 ""。
func topicSummary(path string) string {
	parts := strings.Split(path, "/")
	if len(parts) < 2 {
		return ""
	}
	data, err := os.ReadFile(filepath.Join("exercises", parts[1], "README.md"))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		t = mdLink.ReplaceAllString(t, "$1")
		if i := strings.Index(t, ". "); i > 0 {
			return t[:i+1]
		}
		return t
	}
	return ""
}
