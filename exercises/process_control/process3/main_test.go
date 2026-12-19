// process3
// 区分失败的命令与从未运行的命令。

// I AM NOT DONE
package main_test

import (
	"errors"
	"os"
	"os/exec"
	"strconv"
	"testing"
)

// ExitStatus 运行一个命令并报告它退出时的状态。
//
// 在调用处看起来相似的两种失败其实完全不同。一个运行过并以非零状态退出的
// 命令是一个*结果*：grep 用 1 表示"没有匹配"，测试运行器用 1 表示"测试失败"，
// 而 shell 会高高兴兴地报告这个数字。一个无法启动的命令——不在 PATH 上、
// 不可执行——才是调用方自己世界里的错误。
//
// exec.ExitError 是 os/exec 划出这条界线的方式：err 恰好是 *ExitError 时
// 意味着子进程运行过。应该用 errors.As 来询问，因为 err 可能被包装。
func ExitStatus(name string, args ...string) (int, error) {
	err := exec.Command(name, args...).Run()
	if err == nil {
		return 0, nil
	}
	// FIXME：把两种失败分开。运行过并以非零状态退出的子进程会给出携带其
	// 退出码的 *exec.ExitError——报告该退出码且不返回错误。其他任何情况
	// 都意味着命令从未启动：报告 -1 和该错误。要用 errors.As 来询问，
	// 因为 err 可能被包装。
	_ = errors.As
	return -1, err
}

const helperEnv = "GOLINGS_PROCESS3_HELPER"

// 子进程以环境变量指定的退出码退出。
func TestHelperProcess(t *testing.T) {
	if os.Getenv(helperEnv) == "" {
		t.Skip("not the child")
	}
	code, err := strconv.Atoi(os.Getenv(helperEnv))
	if err != nil {
		code = 1
	}
	os.Exit(code)
}

func helper() (string, []string) {
	return os.Args[0], []string{"-test.run=^TestHelperProcess$"}
}

func TestExitStatusSuccess(t *testing.T) {
	t.Setenv(helperEnv, "0")

	name, args := helper()
	code, err := ExitStatus(name, args...)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if code != 0 {
		t.Errorf("code = %d, want 0", code)
	}
}

func TestExitStatusNonZeroIsNotAnError(t *testing.T) {
	t.Setenv(helperEnv, "3")

	name, args := helper()
	code, err := ExitStatus(name, args...)
	if err != nil {
		t.Fatalf("a command that ran and exited 3 is a result, not an error: %v", err)
	}
	if code != 3 {
		t.Errorf("code = %d, want 3", code)
	}
}

func TestExitStatusCommandNotFound(t *testing.T) {
	code, err := ExitStatus("golings-no-such-command")
	if err == nil {
		t.Fatal("a command that never started must return an error")
	}
	if code != -1 {
		t.Errorf("code = %d, want -1", code)
	}
	if !errors.Is(err, exec.ErrNotFound) {
		t.Errorf("err = %v, want it to wrap exec.ErrNotFound", err)
	}
}
