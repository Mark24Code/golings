package exercises

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"syscall"
	"time"
)

// DefaultTimeout 限定单次练习运行的时长。写一个死锁或无限循环的
// 练习对学习者来说很正常；如果没有限制，它会把 TUI 卡死，除了杀掉
// 终端外没有出路。
const DefaultTimeout = 60 * time.Second

// maxOutput 限制单次运行的 stdout/stderr 保留多少内容。失控的
// 打印循环会在几秒内输出数 GB，而这些内容以前都会被保存在内存中，
// 然后交给渲染器。
const maxOutput = 1 << 20 // 每条流 1 MiB

type Result struct {
	Exercise Exercise
	Out      string
	Err      string
}

// Run 在 DefaultTimeout 下执行练习。
func (e Exercise) Run() (Result, error) {
	ctx, cancel := context.WithTimeout(context.Background(), DefaultTimeout)
	defer cancel()
	return e.RunContext(ctx)
}

// RunContext 执行练习，并在 ctx 结束时停止它。
//
// 命令在各自的进程组中运行，取消时向整个进程组发信号，而不仅仅是直接
// 子进程：`go test` 和 `go run` 是负责派生子进程的监管者，会启动编译后的
// 二进制文件，所以只杀掉父进程会让练习本身继续运行并占着它的 stdout 管道。
func (e Exercise) RunContext(ctx context.Context) (Result, error) {
	cmd := exec.CommandContext(ctx, "go", BuildArgs(e)...)
	moduleEnv(cmd, e)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		// 负 pid 指向整个进程组。使用 SIGKILL 而不是 SIGTERM：
		// 取消的意义就在于立即生效。
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
	// 继承了 stdout 管道的孙进程可能比进程组 kill 活得更久；
	// 没有时限的话，Wait 会因为等待管道 EOF 而永远阻塞。
	cmd.WaitDelay = 3 * time.Second

	var stdout, stderr cappedBuffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	res := Result{Exercise: e, Out: stdout.String(), Err: stderr.String()}
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		res.Err += fmt.Sprintf("\n\n运行超时（%s）——是否陷入了无限循环或死锁？", DefaultTimeout)
	case errors.Is(ctx.Err(), context.Canceled):
		res.Err += "\n\n已取消。"
	}
	return res, err
}

// moduleEnv 将 cmd 指向模块练习自己的目录。GOPROXY=off 让
// modules 章节保持离线：它的依赖全都是本地的，学习者缺少的 require
// 应该立刻失败，而不是作为网络查询去查找。
func moduleEnv(cmd *exec.Cmd, e Exercise) {
	if dir := e.ModuleDir(); dir != "" {
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOPROXY=off")
	}
}

// cappedBuffer 是一个 io.Writer，最多保留 maxOutput 字节，之后
// 记录它已被截断，而不是无限增长。
type cappedBuffer struct {
	buf       bytes.Buffer
	truncated bool
}

func (c *cappedBuffer) Write(p []byte) (int, error) {
	if room := maxOutput - c.buf.Len(); room > 0 {
		if len(p) > room {
			c.buf.Write(p[:room])
			c.truncated = true
		} else {
			c.buf.Write(p)
		}
	} else {
		c.truncated = true
	}
	// 报告完整长度：短写会让 exec 把被截断的流视为损坏的管道，
	// 从而因错误的原因导致运行失败。
	return len(p), nil
}

func (c *cappedBuffer) String() string {
	if c.truncated {
		return fmt.Sprintf("%s\n… 输出已截断，上限为 %d KiB。", c.buf.String(), maxOutput/1024)
	}
	return c.buf.String()
}

// BuildArgs 为 e 构建 `go` 调用命令。
//
// 普通练习以单文件列表的形式传给工具链。包模式练习则传它的目录，
// 因为文件列表只会编译其中点名的文件，包里的其余文件会缺失。
// 模块练习在其模块内运行，其中 `work` 模式会指定该模块的每个包——
// 或它的 go.work 中每个模块的包。
func BuildArgs(e Exercise) []string {
	args := []string{}
	if e.Mode == "compile" {
		args = append(args, "run")
	} else {
		args = append(args, "test", "-v", "-race")
	}

	if e.ModuleDir() != "" {
		return append(args, "work")
	}
	return append(args, "./"+Target(e))
}

// Target 是工具链所指向的路径：在包模式和模块模式下是练习目录，
// 否则是练习文件本身。始终使用斜杠分隔，因此在 Windows 上参数也完全
// 相同。
func Target(e Exercise) string {
	slash := filepath.ToSlash(e.Path)
	if e.Pkg || e.ModuleDir() != "" {
		return path.Dir(slash)
	}
	return slash
}
