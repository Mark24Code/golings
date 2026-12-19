package exercises

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var notDoneRegex = regexp.MustCompile(`(?m)^\s*///?\s*I\s+AM\s+NOT\s+DONE`)

type Exercise struct {
	Name string
	Path string
	Mode string
	Hint string
	// Nudge 和 Stronger 是可选的分级提示，显示在会直接给出答案的
	// Hint 之前：Nudge 解释错误，Stronger 指出在哪里修改以及为什么。
	Nudge    string
	Stronger string
	Desc     string
	// Pkg 标记一个分布在同一目录多个文件中的练习。Path 仍指向主要的
	// 可编辑文件；runner 会编译整个目录，而不是那单个文件。在
	// info.toml 中用 `pkg = true` 设置。
	Pkg bool
	// Race 标记一个 race detector 起关键作用的练习：它在普通 `go test`
	// 下通过，只在 `-race` 下失败。runner 总是传入 -race，所以这在本地
	// 不会改变什么——它让 Web 目录可以提醒：没有检测器的 playground
	// 会把它显示为绿色。在 info.toml 中用 `race = true` 设置。
	Race bool
	// NoPlay 让练习不出现在 playground 中，当它的课程需要 playground
	// 所缺少的东西时，例如在测试中运行 go 命令。在 info.toml 中用
	// `noplay = true` 设置。
	NoPlay bool
}

// HintLevel 是练习分级提示中的一级。
type HintLevel struct {
	Label string
	Text  string
}

// HintLevels 从最温和到完整答案列出提示，跳过练习未定义的层级。
func (e Exercise) HintLevels() []HintLevel {
	var levels []HintLevel
	if e.Nudge != "" {
		levels = append(levels, HintLevel{"引导", e.Nudge})
	}
	if e.Stronger != "" {
		levels = append(levels, HintLevel{"更强引导", e.Stronger})
	}
	label := "提示"
	if levels != nil {
		label = "答案"
	}
	return append(levels, HintLevel{label, e.Hint})
}

// ModuleDir 在练习本身是一个独立 Go 模块或工作区时（练习文件旁边
// 有 go.mod 或 go.work）返回练习所在目录，否则返回 ""。
// 这种练习无法从仓库根目录构建：根模块不包含其包，因此工具链必须在
// 其内部运行。
func (e Exercise) ModuleDir() string {
	dir := filepath.Dir(e.Path)
	for _, f := range []string{"go.mod", "go.work"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err == nil {
			return dir
		}
	}
	return ""
}

// Notes 返回练习的教学讲解：练习旁边的 notes.md 文件内容，
// 不存在时返回 ""。学习者解出练习后（或按需通过 Explain 键）显示，
// 用来解释练习涉及的语言细节。
func (e Exercise) Notes() string {
	data, err := os.ReadFile(filepath.Join(filepath.Dir(e.Path), "notes.md"))
	if err != nil {
		return ""
	}
	return strings.TrimRight(string(data), "\n")
}

// Chapter 返回主题的长篇讲解——包含练习的目录中的 README.md——
// 不存在时返回 ""。Notes 解释单个练习；chapter 解释整个主题背后的
// 机制。
func (e Exercise) Chapter() string {
	data, err := os.ReadFile(filepath.Join(filepath.Dir(filepath.Dir(e.Path)), "README.md"))
	if err != nil {
		return ""
	}
	return strings.TrimRight(string(data), "\n")
}

func (e Exercise) State() State {
	data, err := os.ReadFile(e.Path)
	if err != nil {
		return Pending
	}

	if notDoneRegex.Match(data) {
		return Pending
	}
	return Done
}

type State int

const (
	Pending State = iota + 1
	Done
)

func (s State) String() string {
	return [...]string{"待完成", "已完成"}[s-1]
}
