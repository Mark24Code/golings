// Command gen 根据 info.toml + 练习源码 + 每个主题的
// README 生成 golings 目录数据（catalog.ts、每个练习的详情
// Markdown、重定向）。从仓库根目录运行：`go run ./web/gen`。
package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/madhank93/golings/golings/exercises"
	"github.com/madhank93/golings/web/internal/play"
)

const (
	infoFile    = "info.toml"
	legacyDir   = "web/src/content/docs/curriculum" // 已退役页面，已并入 /catalog —— 存在则移除
	dataDir     = "web/src/data"                    // catalog.ts + /catalog 的重定向
	detailsDir  = "web/src/data/lesson-details"     // 每个练习的详情 Markdown
	seriesDir   = "web/src/content/docs/series"     // 已退役章节页面 —— 存在则移除
	chaptersDir = "web/src/data/chapters"           // 目录用的每个主题章节 Markdown
	exerciseR   = "exercises"
)

// tier 将主题分组为从入门到高级的章节（镜像 CURRICULUM.md）。
type tier struct {
	name   string
	topics []string
}

var tiers = []tier{
	{"入门 · 基础", []string{"variables", "primitive_types", "if", "switch", "functions", "more_functions", "strings"}},
	{"入门 · 集合与循环", []string{"arrays", "slices", "loops", "maps", "range"}},
	{"中级 · 类型与方法", []string{"structs", "pointers", "methods", "interfaces", "enums", "type_aliases"}},
	{"中级 · 函数与错误", []string{"anonymous_functions", "defer", "errors", "testing"}},
	{"中级 · 泛型与现代 Go", []string{"generics", "modern", "iterators"}},
	{"中级 · 包与模块", []string{"modules"}},
	{"中级 · 可测试设计", []string{"dependency_injection", "mocking"}},
	{"高级 · 并发", []string{"concurrent", "channels", "select", "sync", "context", "concurrency_patterns", "goroutine_safety", "synctest"}},
	{"高级 · 标准库与 I/O", []string{"stdlib_essentials", "maps_package", "structured_logging", "reflection", "unsafe_pkg", "files", "http_client"}},
	{"高级 · 构建应用", []string{"http_server", "http_server_advanced", "cli"}},
	{"高级 · 测试与应用", []string{"testing_advanced", "profiling", "applied"}},
	{"毕业项目 · 日志摄取服务", []string{"capstone"}},
	{"系统 · byox 入门", []string{"net_tcp", "binary_encoding", "process_control"}},
}

// tierColors 为同一 tier 中的每个主题在 /catalog 上提供相同的芯片颜色。
var tierColors = []string{
	"#4fa86d", "#3b9eff", "#7c6af5", "#d29922", "#9b5de5",
	"#1f8a9c", "#c53030", "#e36f0e", "#db6d28", "#e85d9f",
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
}

func run() error {
	exs, err := exercises.List(infoFile)
	if err != nil {
		return err
	}
	byTopic := map[string][]exercises.Exercise{}
	for _, e := range exs {
		t := topicOf(e.Path)
		byTopic[t] = append(byTopic[t], e)
	}

	// 每个主题都必须归入某个 tier，否则它的练习会从站点上
	// 悄悄消失（9 个 Phase-5 主题曾发生过这种情况）。
	if err := checkCoverage(byTopic); err != nil {
		return err
	}

	// 旧的按主题课程页面已并入 /catalog（见重定向）——
	// 从过时的检出中清除它们，避免它们被构建。
	if err := os.RemoveAll(legacyDir); err != nil {
		return err
	}

	if err := writeCatalog(byTopic); err != nil {
		return err
	}
	if err := writeChapters(); err != nil {
		return err
	}
	return writeRedirects()
}

// writeChapters 将每个主题 README 渲染为目录弹窗用的章节 Markdown。
// README 仍是唯一来源：TUI 和 GitHub 直接读取它，
// 站点读取的是它的这份渲染结果。
func writeChapters() error {
	// /series/* 页面已并入目录 —— 从过时的检出中移除它们，
	// 避免它们被构建。
	if err := os.RemoveAll(seriesDir); err != nil {
		return err
	}
	if err := os.RemoveAll(chaptersDir); err != nil {
		return err
	}
	if err := os.MkdirAll(chaptersDir, 0o755); err != nil {
		return err
	}

	for _, ti := range tiers {
		for _, topic := range ti.topics {
			body := readme(topic)
			if body == "" {
				continue
			}
			var b strings.Builder
			fmt.Fprintf(&b, "---\ntitle: %s\n---\n\n", pretty(topic))
			fmt.Fprintf(&b, "%s\n", chapterHTML(exercises.StripFences(body, "ascii")))
			if err := os.WriteFile(filepath.Join(chaptersDir, topic+".md"), []byte(b.String()), 0o644); err != nil {
				return err
			}
		}
	}
	return nil
}

// chapterHTML 为目录弹窗准备章节内容：相邻链接变成
// 目录深链接，mermaid 围栏变成 <pre class="mermaid">，由
// 弹窗的惰性 mermaid 渲染过程渲染（围栏会保持为代码块，因为
// 弹窗在页面加载后才注入 HTML）。
func chapterHTML(md string) string {
	md = topicLink.ReplaceAllString(md, "](/catalog/?chapter=$1)")
	return mermaidFence.ReplaceAllStringFunc(md, func(block string) string {
		src := mermaidFence.FindStringSubmatch(block)[1]
		return "<pre class=\"mermaid\">" + escapeHTML(strings.TrimRight(src, "\n")) + "</pre>"
	})
}

// escapeHTML 转义那三个字符，否则它们可能提前结束 <pre>
// 或被当作标记解析。Mermaid 解析元素的文本内容，因此
// 它能看到还原的原始字符。
func escapeHTML(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

// 应用于章节和笔记、在进入目录前的链接重写。
var (
	topicLink    = regexp.MustCompile(`\]\(\.\./([a-z_]+)/\)`)
	readmeLink   = regexp.MustCompile(`\]\(\.\./README\.md\)`)
	mermaidFence = regexp.MustCompile("(?s)```mermaid\n(.*?)```")
)

// writeRedirects 将已退役的课程 URL 映射到目录，使旧链接
// 继续可用：主题页面深链接到主题过滤器。
func writeRedirects() error {
	m := map[string]string{"/curriculum/": "/catalog/"}
	for _, ti := range tiers {
		for _, topic := range ti.topics {
			m["/curriculum/"+topic+"/"] = "/catalog/?topic=" + topic
		}
	}
	out, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dataDir, "curriculum-redirects.json"), append(out, '\n'), 0o644)
}

// checkCoverage 在 info.toml 有 tiers 表未归类的主题时失败。
func checkCoverage(byTopic map[string][]exercises.Exercise) error {
	placed := map[string]bool{}
	for _, ti := range tiers {
		for _, t := range ti.topics {
			placed[t] = true
		}
	}
	var missing []string
	for t := range byTopic {
		if !placed[t] {
			missing = append(missing, t)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return fmt.Errorf("topics missing from the tiers table: %s", strings.Join(missing, ", "))
	}
	return nil
}

// writeCatalog 生成 /catalog 数据：src/data/catalog.ts（页面在
// 构建时渲染的类型化条目）和 src/data/lesson-details/<name>.md
// （源码、提示和解答，按需获取到弹窗中，使剧透永远不会随表格
// 加载）。
func writeCatalog(byTopic map[string][]exercises.Exercise) error {
	if err := os.RemoveAll(detailsDir); err != nil {
		return err
	}
	if err := os.MkdirAll(detailsDir, 0o755); err != nil {
		return err
	}

	var b strings.Builder
	b.WriteString("// 由 `go run ./web/gen` 根据 info.toml 自动生成——请勿手动编辑。\n\n")
	b.WriteString("export type CatalogEntry = {\n")
	b.WriteString("  topic: string;\n  slug: string;\n  mode: 'compile' | 'test';\n")
	b.WriteString("  description: string;\n  path: string;\n  play?: string;\n  playWasm?: true;\n  race?: true;\n};\n\n")

	b.WriteString("export const TOPICS: Record<string, { label: string; tier: string; color: string; learn: string }> = {\n")
	for i, ti := range tiers {
		color := tierColors[i%len(tierColors)]
		for _, topic := range ti.topics {
			fmt.Fprintf(&b, "  %s: { label: %s, tier: %s, color: %s, learn: %s },\n",
				js(topic), js(pretty(topic)), js(ti.name), js(color), js(learnText(topic)))
		}
	}
	b.WriteString("};\n\n")

	// playground 片段在带外刷新（`mise run playground-links`），
	// 因为分享需要网络，而此生成器必须在 CI 中离线运行。
	// 自上次分享后被编辑的练习没有当前片段，因此
	// 它就不会获得链接。
	links, err := play.LoadLinks()
	if err != nil {
		return err
	}
	var unlinked []string

	b.WriteString("export const CATALOG: CatalogEntry[] = [\n")
	for _, ti := range tiers {
		for _, topic := range ti.topics {
			for _, e := range byTopic[topic] {
				link, linked := play.LinkFor(links, e)
				if _, built := play.Build(e); !linked && built {
					unlinked = append(unlinked, e.Name)
				}
				fmt.Fprintf(&b, "  { topic: %s, slug: %s, mode: %s, description: %s, path: %s%s%s },\n",
					js(topic), js(e.Name), js(e.Mode), js(e.Description()), js(e.Path), playFields(link, linked), raceField(e))
				if err := writeDetail(e); err != nil {
					return err
				}
			}
		}
	}
	if len(unlinked) > 0 {
		fmt.Fprintf(os.Stderr, "gen: no playground snippet for %d exercise(s) — run `mise run playground-links`: %s\n",
			len(unlinked), strings.Join(unlinked, " "))
	}
	b.WriteString("];\n")
	return os.WriteFile(filepath.Join(dataDir, "catalog.ts"), []byte(b.String()), 0o644)
}

// raceField 标记一个 race detector 起关键作用的条目。
// playground 没有检测器，所以目录会注明这一点，而不是
// 让浏览器中的绿色运行被当成已解决的练习。
func raceField(e exercises.Exercise) string {
	if !e.Race {
		return ""
	}
	return ", race: true"
}

// playFields 渲染目录条目可选的 playground 属性。
// playWasm 标记只有 goplay.tools 能运行的多文件片段。被阻止的
// 链接不渲染任何内容：片段存在但 playground 无法运行它。
func playFields(l play.Link, linked bool) string {
	if !linked || l.Blocked {
		return ""
	}
	out := ", play: " + js(l.ID)
	if l.Wasm {
		out += ", playWasm: true"
	}
	return out
}

// writeDetail 将一个练习的弹窗内容渲染为 Markdown：
// 故意损坏的源码，然后是提示和完整解答（从 solution 分支
// 读取），每一项都放在 <details> 后面，因此打开弹窗不会
// 剧透任何内容。所有内容都在这里生成——前端没有任何手工
// 维护的内容。
func writeDetail(e exercises.Exercise) error {
	files, err := sourceFiles(e)
	if err != nil {
		return err
	}

	var b strings.Builder
	fmt.Fprintf(&b, "---\ntitle: %s\n---\n\n", e.Name)

	// 每部分一个手风琴，按学习者遇到它们的顺序排列：
	// 损坏的源码是打开的，所有会泄露答案的内容初始都是关闭的。
	var src strings.Builder
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		fmt.Fprintf(&src, "```%s title=%q\n%s\n```\n\n", fence(f), title(e, f), strings.TrimRight(string(data), "\n"))
	}
	b.WriteString(section("初始代码", src.String(), true))

	// 分级提示，先温和后直接。Nudge 是带 `code` 片段的散文；
	// 最后一级会给出答案，通常是一个代码片段，因此它保持围栏形式，
	// 并保留“提示”标题，以便与“解答”卡片区分开。
	levels := e.HintLevels()
	for i, l := range levels {
		h := strings.TrimSpace(l.Text)
		switch {
		case h == "":
		case i < len(levels)-1:
			b.WriteString(section(l.Label, h+"\n", false))
		default:
			b.WriteString(section("提示", "```text\n"+h+"\n```\n", false))
		}
	}

	var sol strings.Builder
	for _, f := range files {
		data, ok := solutionFile(f)
		if !ok {
			continue
		}
		fmt.Fprintf(&sol, "```%s title=%q\n%s\n```\n\n", fence(f), title(e, f), strings.TrimRight(data, "\n"))
	}
	if sol.Len() > 0 {
		b.WriteString(section("解答", sol.String(), false))
	}

	// 教学笔记：带注释的讲解、常见陷阱和参考资料。默认
	// 像解答一样关闭，因为它们包含答案。
	if n := strings.TrimSpace(e.Notes()); n != "" {
		n = readmeLink.ReplaceAllString(n, "](/catalog/?chapter="+topicOf(e.Path)+")")
		b.WriteString(section("讲解", exercises.StripFences(n, "ascii"), false))
	}

	return os.WriteFile(filepath.Join(detailsDir, e.Name+".md"), []byte(b.String()), 0o644)
}

// sourceFiles 列出弹窗显示的内容：练习目录中的 Go 文件，
// 或者对于模块练习，其目录树中的每个 Go、go.mod 和 go.work
// 文件，因为课程既在代码中也在布局中。
func sourceFiles(e exercises.Exercise) ([]string, error) {
	dir := filepath.Dir(e.Path)
	if e.ModuleDir() == "" {
		files, err := filepath.Glob(filepath.Join(dir, "*.go"))
		sort.Strings(files)
		return files, err
	}
	var files []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "vendor" {
			return filepath.SkipDir
		}
		switch filepath.Ext(p) {
		case ".go", ".mod", ".work":
			files = append(files, p)
		}
		return nil
	})
	return files, err
}

// title 命名相对于其练习的文件，使 ledger/ledger.go 和
// go.mod 读起来像学习者看到的目录树。
func title(e exercises.Exercise, f string) string {
	rel, err := filepath.Rel(filepath.Dir(e.Path), f)
	if err != nil {
		return filepath.Base(f)
	}
	return filepath.ToSlash(rel)
}

func fence(f string) string {
	if filepath.Ext(f) == ".go" {
		return "go"
	}
	return "text"
}

// section 将练习的一部分包裹在目录样式化为手风琴卡片的
// <details> 中。剧透内容（提示、解答、讲解）保持关闭。
func section(title, body string, open bool) string {
	attr := ""
	if open {
		attr = " open"
	}
	return fmt.Sprintf("<details%s>\n<summary>%s</summary>\n\n%s\n</details>\n\n", attr, title, strings.TrimRight(body, "\n")+"\n")
}

// solutionRef 是第一个能解析到 solution 分支的 git ref，
// 如果没有则返回 ""（此时弹窗就没有解答部分）。
var solutionRef = func() string {
	for _, ref := range []string{"origin/solution", "solution"} {
		if err := exec.Command("git", "rev-parse", "--verify", "--quiet", ref).Run(); err == nil {
			return ref
		}
	}
	fmt.Fprintln(os.Stderr, "gen: no solution branch found — catalog details will have no solution sections")
	return ""
}()

// solutionFile 返回 path 在 solution 分支中的完成版本。
func solutionFile(path string) (string, bool) {
	if solutionRef == "" {
		return "", false
	}
	out, err := exec.Command("git", "show", solutionRef+":"+filepath.ToSlash(path)).Output()
	if err != nil {
		return "", false
	}
	return string(out), true
}

// js 将 s 渲染为 JavaScript 字符串字面量。
func js(s string) string {
	out, _ := json.Marshal(s)
	return string(out)
}

var mdLink = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)

// learnText 返回主题的开头说明文字，作为适合弹出层的纯文本：
// 链接展开，段落保留为空行分隔。只取引言——
// 章节的其余部分在 /series/<topic> 有自己的页面。
func learnText(topic string) string {
	var paras []string
	for _, para := range strings.Split(intro(readme(topic)), "\n\n") {
		para = strings.TrimSpace(para)
		if para == "" {
			continue
		}
		para = strings.ReplaceAll(para, "\n", " ")
		paras = append(paras, mdLink.ReplaceAllString(para, "$1"))
	}
	return strings.Join(paras, "\n\n")
}

// intro 返回章节的开头说明文字：第一个章节标题之前的
// 所有内容。它必须能独立成立——目录弹窗只显示这些。
func intro(body string) string {
	if i := strings.Index(body, "\n## "); i >= 0 {
		body = body[:i]
	}
	return strings.TrimSpace(body)
}

// readme 返回主题 README 并去掉开头的 H1（弹窗已有
// 标题），没有 README 时返回 ""。
func readme(topic string) string {
	data, err := os.ReadFile(filepath.Join(exerciseR, topic, "README.md"))
	if err != nil {
		return ""
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) > 0 && strings.HasPrefix(lines[0], "# ") {
		lines = lines[1:]
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func topicOf(path string) string {
	parts := strings.Split(path, "/")
	if len(parts) >= 2 {
		return parts[1]
	}
	return path
}

// topicLabels 将主题 slug 映射到目录站点上显示的中文名称。
var topicLabels = map[string]string{
	"variables":            "变量",
	"primitive_types":      "基本类型",
	"if":                   "if 条件",
	"switch":               "switch 分支",
	"functions":            "函数",
	"more_functions":       "更多函数",
	"strings":              "字符串",
	"arrays":               "数组",
	"slices":               "切片",
	"loops":                "循环",
	"maps":                 "映射",
	"range":                "range 遍历",
	"structs":              "结构体",
	"pointers":             "指针",
	"methods":              "方法",
	"interfaces":           "接口",
	"enums":                "枚举",
	"type_aliases":         "类型别名",
	"anonymous_functions":  "匿名函数",
	"defer":                "defer",
	"errors":               "错误",
	"testing":              "测试",
	"generics":             "泛型",
	"modern":               "现代 Go",
	"iterators":            "迭代器",
	"modules":              "模块与包",
	"dependency_injection": "依赖注入",
	"mocking":              "测试替身（Mock）",
	"concurrent":           "并发（goroutine）",
	"channels":             "通道",
	"select":               "select",
	"sync":                 "同步原语",
	"context":              "Context",
	"concurrency_patterns": "并发模式",
	"goroutine_safety":     "goroutine 安全性",
	"synctest":             "确定性时间（synctest）",
	"stdlib_essentials":    "标准库要点",
	"maps_package":         "maps 包",
	"structured_logging":   "结构化日志（slog）",
	"reflection":           "反射",
	"unsafe_pkg":           "unsafe 包",
	"files":                "文件",
	"http_client":          "HTTP 客户端",
	"http_server":          "HTTP 服务器",
	"http_server_advanced": "高级 HTTP 服务器",
	"cli":                  "CLI（flag）",
	"testing_advanced":     "高级测试",
	"profiling":            "性能分析",
	"applied":              "综合应用",
	"capstone":             "毕业项目",
	"net_tcp":              "网络（TCP）",
	"binary_encoding":      "二进制编码",
	"process_control":      "进程控制",
}

func pretty(topic string) string {
	if label, ok := topicLabels[topic]; ok {
		return label
	}
	words := strings.Split(topic, "_")
	for i, w := range words {
		if w != "" {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
	}
	return strings.Join(words, " ")
}
