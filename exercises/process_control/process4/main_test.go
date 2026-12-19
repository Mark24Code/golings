// process4
// 捕获终止信号，而不是因它而死。

// I AM NOT DONE
package main_test

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"syscall"
	"testing"
	"time"
)

// ShutdownContext 返回一个 context，它在 SIGINT 或 SIGTERM 到来时被取消，
// 或者在 parent 被取消时被取消，以先发生者为准。返回的函数会释放处理函数
// 并取消该 context；调用方应当 defer 它。
//
// SIGTERM 的默认处置是原地杀死进程：不执行 defer 的函数，不刷新缓冲区，不道别。
// 注册处理函数会针对你指定的信号替换这一行为——而且仅限这些信号，所以 SIGKILL
// 仍然无法被捕获，这正是"kill -9 会留下锁文件"是一类真实 bug 的原因。
//
// 释放处理函数与安装它同样重要。一个在停止监听之后仍继续吞掉 SIGTERM 的进程，
// 就是一个没人能礼貌地停止的进程。
func ShutdownContext(parent context.Context) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(parent)

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT)
	// FIXME：这里有三处错误。
	//
	//  1. SIGTERM 是监控程序、init 系统或 `kill` 发送的信号；
	//     只监听 SIGINT 只能捕获 Ctrl-C，别的都不行。
	//  2. 从来没有人从 ch 接收，所以信号被注册之后就被忽略了。
	//     在信号到来时取消 ctx。
	//  3. 返回的函数除了取消之外，还必须释放处理函数，
	//     否则之后的 SIGTERM 会继续被一个没人读取的通道吞掉。
	//
	// signal.NotifyContext 能在一次调用中完成这三件事——或者自己用一个
	// goroutine 构建它，值得亲手做一次来看看它由什么组成。
	return ctx, cancel
}

const helperEnv = "GOLINGS_PROCESS4_HELPER"

// 子进程安装处理函数、声明自己就绪，然后等待被通知停止。"ready" 这一行只有在
// 处理函数就位后才会打印——在此之前发信号会以默认处置杀死它，那样这个测试
// 就会变得不稳定，而不是正确地失败。
func TestHelperProcess(t *testing.T) {
	if os.Getenv(helperEnv) != "1" {
		t.Skip("not the child")
	}
	base, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	ctx, stop := ShutdownContext(base)
	defer stop()

	fmt.Println("ready")
	<-ctx.Done()
	fmt.Println("caught")
	os.Exit(0)
}

func TestShutdownContextCatchesSIGTERM(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("signals are a Unix mechanism; Windows has no SIGTERM to send")
	}
	t.Setenv(helperEnv, "1")

	cmd := exec.Command(os.Args[0], "-test.run=^TestHelperProcess$")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill() //nolint:errcheck

	sc := bufio.NewScanner(stdout)
	if !sc.Scan() || sc.Text() != "ready" {
		t.Fatalf("the child never became ready (got %q)", sc.Text())
	}

	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	if !sc.Scan() {
		t.Fatal("the child died on SIGTERM instead of catching it")
	}
	if got := sc.Text(); got != "caught" {
		t.Errorf("child printed %q, want %q", got, "caught")
	}
	if err := cmd.Wait(); err != nil {
		t.Errorf("child exited with %v, want a clean exit", err)
	}
}

func TestShutdownContextFollowsItsParent(t *testing.T) {
	parent, cancelParent := context.WithCancel(context.Background())
	ctx, stop := ShutdownContext(parent)
	defer stop()

	select {
	case <-ctx.Done():
		t.Fatal("the context is done before anything happened")
	default:
	}

	cancelParent()
	select {
	case <-ctx.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("cancelling the parent did not cancel the shutdown context")
	}
	if !errors.Is(ctx.Err(), context.Canceled) {
		t.Errorf("ctx.Err() = %v, want context.Canceled", ctx.Err())
	}
}

func TestShutdownContextStopReleasesTheHandler(t *testing.T) {
	ctx, stop := ShutdownContext(context.Background())
	stop()

	select {
	case <-ctx.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("stop() must cancel the context as well as release the handler")
	}
}
