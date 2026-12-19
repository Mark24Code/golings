// process2
// 通过 stdin 给子进程喂入输入，并读取它写回的内容。

// I AM NOT DONE
package main_test

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// Filter 以 input 作为标准输入运行一个命令，并返回其标准输出（去除末尾
// 换行）。
//
// 把 Stdin 设为一个 reader 会让 os/exec 完成管道连接：它把 reader 复制进
// 管道，并且——这是最重要的部分——在 reader 耗尽时关闭管道。否则一个读到
// EOF 的子进程永远看不到 EOF，两个进程就会永远互相等待。
func Filter(input, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	// FIXME：把 `input` 作为子进程的标准输入交给它，运行它，并返回其 stdout
	// （修剪末尾换行）。子进程会一直读到 EOF，所以无论你接上什么，它都必须
	// 会结束——永不关闭的管道是死锁，不是错误。
	_ = strings.NewReader
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

const helperEnv = "GOLINGS_PROCESS2_HELPER"

// 子进程会把收到的每一行转成大写，直到 stdin 到达 EOF。
func TestHelperProcess(t *testing.T) {
	if os.Getenv(helperEnv) != "1" {
		t.Skip("not the child")
	}
	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		fmt.Println(strings.ToUpper(sc.Text()))
	}
	os.Exit(0)
}

func helper() (string, []string) {
	return os.Args[0], []string{"-test.run=^TestHelperProcess$"}
}

func TestFilter(t *testing.T) {
	t.Setenv(helperEnv, "1")

	name, args := helper()
	got, err := Filter("one\ntwo\n", name, args...)
	if err != nil {
		t.Fatal(err)
	}
	if got != "ONE\nTWO" {
		t.Errorf("got %q, want %q", got, "ONE\nTWO")
	}
}

// 读到 EOF 的子进程只有在其 stdin 被关闭时才会结束。如果这个测试一直挂起
// 直到运行器超时，那就是这个 bug。
func TestFilterClosesStdin(t *testing.T) {
	t.Setenv(helperEnv, "1")

	name, args := helper()
	got, err := Filter("only one line\n", name, args...)
	if err != nil {
		t.Fatal(err)
	}
	if got != "ONLY ONE LINE" {
		t.Errorf("got %q, want %q", got, "ONLY ONE LINE")
	}
}

func TestFilterEmptyInput(t *testing.T) {
	t.Setenv(helperEnv, "1")

	name, args := helper()
	got, err := Filter("", name, args...)
	if err != nil {
		t.Fatal(err)
	}
	if got != "" {
		t.Errorf("got %q, want empty", got)
	}
}
