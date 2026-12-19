package exercises

import (
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
)

// Status 是 TUI 使用的练习丰富、带门控的状态。它比 State 更细：
// 只有移除标记、编译/测试干净且 golangci-lint 也干净时，
// 练习才会达到 StatusDone。
type Status int

const (
	StatusPending  Status = iota // 编译/测试通过，但标记仍然存在
	StatusFailing                // Run() 失败（编译错误或测试失败）
	StatusLintFail               // 标记已移除，Run() 通过，但 lint 不干净
	StatusDone                   // 标记已移除，Run() 通过，lint 干净
)

func (s Status) String() string {
	switch s {
	case StatusPending:
		return "Pending"
	case StatusFailing:
		return "Failing"
	case StatusLintFail:
		return "LintFail"
	case StatusDone:
		return "Done"
	default:
		return "Unknown"
	}
}

// Verify 计算 e 的门控状态。它总是运行练习（让学习者在
// 做题时看到编译/测试输出），然后——只有运行通过且 "I AM NOT DONE"
// 标记被移除后——才进行 lint。返回的 Result 携带要展示给学习者的输出。
func (e Exercise) Verify() (Status, Result) {
	ctx, cancel := context.WithTimeout(context.Background(), DefaultTimeout)
	defer cancel()
	return e.VerifyContext(ctx)
}

// VerifyContext 是 Verify，在 ctx 结束时放弃运行。
func (e Exercise) VerifyContext(ctx context.Context) (Status, Result) {
	result, err := e.RunContext(ctx)
	if err != nil {
		return StatusFailing, result
	}

	// 编译/测试通过。必须移除标记才算完成。
	if e.State() == Pending {
		return StatusPending, result
	}

	if ok, out := LintContext(ctx, e); !ok {
		result.Out = out
		result.Err = ""
		return StatusLintFail, result
	}

	return StatusDone, result
}

// Lint 对练习所在目录运行 golangci-lint。干净时返回 (true, "")。
// 如果未安装 golangci-lint，它会优雅降级（返回 true 并附带说明），
// 而不是永远阻碍进度。
func Lint(e Exercise) (bool, string) {
	ctx, cancel := context.WithTimeout(context.Background(), DefaultTimeout)
	defer cancel()
	return LintContext(ctx, e)
}

// LintContext 是 Lint，在 ctx 结束时放弃运行。
func LintContext(ctx context.Context, e Exercise) (bool, string) {
	targets := []string{"./" + filepath.Dir(e.Path)}
	if e.ModuleDir() != "" {
		// golangci-lint 在 go.work 根目录下既不理解 `work` 模式也不理解
		// ./...，因此按目录逐个 lint 每个主模块的目录树。
		list := exec.CommandContext(ctx, "go", "list", "-m", "-f", "{{.Dir}}/...")
		moduleEnv(list, e)
		out, err := list.CombinedOutput()
		if err != nil {
			return false, string(out)
		}
		targets = strings.Fields(string(out))
	}
	cmd := exec.CommandContext(ctx, "golangci-lint", append([]string{"run"}, targets...)...)
	moduleEnv(cmd, e)
	out, err := cmd.CombinedOutput()
	if err == nil {
		return true, ""
	}

	var execErr *exec.Error
	if errors.As(err, &execErr) {
		// 二进制缺失 / 不可执行 — 跳过该门控
		return true, "未找到 golangci-lint；已跳过 lint 检查"
	}

	// 非零退出 => 存在 lint 问题
	return false, string(out)
}
