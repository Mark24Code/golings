// process1
// 运行一个子进程并捕获它打印的内容。

// I AM NOT DONE
package main_test

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// RunAndCapture 运行一个命令，并返回其标准输出（去除末尾空白）。
// 标准错误不属于结果的一部分。
//
// Output 会运行命令直到完成并为你收集 stdout；不需要自己接管道，也不需要
// 调用 Wait。自己从管道读取却忘记 Wait 会留下一个僵尸子进程。
func RunAndCapture(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	// FIXME：运行 cmd 并返回它打印到 stdout 的内容（修剪末尾换行）。
	// *exec.Cmd 上的一个方法就能运行它并为你收集 stdout——它的兄弟方法会
	// 同时收集 stdout 和 stderr，那不是这个函数所承诺的行为。
	_ = cmd
	return "", nil
}

// 测试需要一个真实的子进程，而最可移植的选择就是这个测试二进制自身：
// 带着一个环境变量标记重新运行它，该标记会让它表现得像子进程。这是
// os/exec 自身测试使用的模式——无需 shell，无需 coreutils，在 `go test`
// 能运行的任何地方都能工作。
const helperEnv = "GOLINGS_PROCESS1_HELPER"

func TestHelperProcess(t *testing.T) {
	if os.Getenv(helperEnv) != "1" {
		t.Skip("not the child")
	}
	fmt.Fprintln(os.Stdout, "hello from the child")
	fmt.Fprintln(os.Stderr, "a warning nobody asked for")
	os.Exit(0)
}

// helper 返回将本二进制作为子进程重新运行的命令。
func helper() (string, []string) {
	return os.Args[0], []string{"-test.run=^TestHelperProcess$"}
}

func withHelperEnv(t *testing.T) {
	t.Helper()
	t.Setenv(helperEnv, "1")
}

func TestRunAndCaptureStdout(t *testing.T) {
	withHelperEnv(t)

	name, args := helper()
	got, err := RunAndCapture(name, args...)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "hello from the child") {
		t.Errorf("got %q, want it to contain %q", got, "hello from the child")
	}
}

func TestRunAndCaptureLeavesOutStderr(t *testing.T) {
	withHelperEnv(t)

	name, args := helper()
	got, err := RunAndCapture(name, args...)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "a warning nobody asked for") {
		t.Error("stderr leaked into the result — Output and CombinedOutput are different calls")
	}
}

func TestRunAndCaptureMissingCommand(t *testing.T) {
	if _, err := RunAndCapture("golings-no-such-command"); err == nil {
		t.Error("a command that does not exist must be an error")
	}
}
