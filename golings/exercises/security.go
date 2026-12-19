package exercises

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"
)

// PathRoot 是练习路径唯一允许指向的目录树。它是一个
// var（不是 const），以便加载不同布局的 fixture info.toml 文件的测试
// 可以通过将它设为 "" 来关闭限制。生产代码保留默认值。
var PathRoot = "exercises"

// validatePath 拒绝可能逃出 exercises 目录树的练习路径。
//
// info.toml 基本可信，但格式错误或恶意的条目绝不能让
// `go run`、golangci-lint、编辑器或 reset 接触仓库 exercises/ 目录之外的文件。
// 在加载时集中验证一次（而不是只在 runner 中验证）可保护
// Exercise.Path 的每个使用者，并让坏条目在加载时就以清晰的
// 消息快速失败，而不是等到执行时。
//
// 只有路径非空、相对、已是规范形式（因此 "a/../b" 和 "./a" 之类的
// 遍历技巧会直接被拒绝），并且以 PathRoot 为根时才会接受。
func validatePath(p string) error {
	if p == "" {
		return fmt.Errorf("练习路径为空")
	}
	if filepath.IsAbs(p) || path.IsAbs(p) || strings.HasPrefix(p, "\\") {
		return fmt.Errorf("练习路径必须是相对路径：%q", p)
	}

	// 规范化为正斜杠，使规则在 Windows 上表现一致。
	slash := filepath.ToSlash(p)
	if slash != path.Clean(slash) {
		return fmt.Errorf("练习路径不是规范形式（可能存在路径穿越）：%q", p)
	}
	if PathRoot != "" && slash != PathRoot && !strings.HasPrefix(slash, PathRoot+"/") {
		return fmt.Errorf("练习路径逃出了 %s/：%q", PathRoot, p)
	}
	return nil
}
