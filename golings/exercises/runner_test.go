package exercises

import (
	"context"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"
)

// hangFixture 是一个永不终止的练习。在 RunContext 出现之前，
// 在 TUI 里选中它会把整个程序卡死，且无路可退。
var hangFixture = Exercise{
	Name: "hang1",
	Path: "../fixtures/hang1/main.go",
	Mode: "compile",
}

// pkgFixture 跨两个文件：Greet 位于 greet.go，而不是 main_test.go。
// 只把单文件列表交给 `go test` 的 runner 会在这里以
// "undefined: Greet" 失败，这正是包模式所防止的回归。
var pkgFixture = Exercise{
	Name: "pkg1",
	Path: "../fixtures/pkg1/main_test.go",
	Mode: "test",
	Pkg:  true,
}

// modFixture 是它自己的模块：从仓库根目录运行时，`go test` 会报告
// 主模块不包含该包。
var modFixture = Exercise{
	Name: "mod1",
	Path: "../fixtures/mod1/mod1_test.go",
	Mode: "test",
}

func TestRunContextHonoursDeadline(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go toolchain not on PATH")
	}
	// 足够宽裕以覆盖编译 fixture 的时间，又足够短，使回归会令测试失败
	// 而不是一直挂起。
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	done := make(chan Result, 1)
	go func() {
		res, _ := hangFixture.RunContext(ctx)
		done <- res
	}()

	select {
	case res := <-done:
		if !strings.Contains(res.Err, "已取消") && !strings.Contains(res.Err, "运行超时") {
			t.Errorf("run ended without a cancellation note; stderr = %q", res.Err)
		}
	case <-time.After(60 * time.Second):
		t.Fatal("RunContext ignored its deadline")
	}
}

func TestRunContextCancelReturnsPromptly(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go toolchain not on PATH")
	}
	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan struct{})
	go func() {
		_, _ = hangFixture.RunContext(ctx)
		close(done)
	}()

	// 给它足够时间编译并开始循环，然后拔掉插头。
	time.Sleep(8 * time.Second)
	cancel()

	select {
	case <-done:
	case <-time.After(30 * time.Second):
		t.Fatal("cancel did not stop the run: the process group outlived it")
	}
}

func TestCappedBufferTruncates(t *testing.T) {
	var b cappedBuffer
	chunk := strings.Repeat("x", 4096)
	for written := 0; written < maxOutput+8192; written += len(chunk) {
		n, err := b.Write([]byte(chunk))
		if err != nil {
			t.Fatalf("Write: %v", err)
		}
		// 短写会让 exec 把流视为损坏的管道，从而因错误的原因导致
		// 运行失败。
		if n != len(chunk) {
			t.Fatalf("Write returned %d, want %d", n, len(chunk))
		}
	}
	out := b.String()
	if !strings.Contains(out, "输出已截断") {
		t.Error("oversized output was not marked as truncated")
	}
	if len(out) > maxOutput+256 {
		t.Errorf("retained %d bytes, want at most maxOutput plus the notice", len(out))
	}
}

func TestCappedBufferPassesSmallOutputThrough(t *testing.T) {
	var b cappedBuffer
	if _, err := b.Write([]byte("hello")); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if got := b.String(); got != "hello" {
		t.Errorf("got %q, want %q", got, "hello")
	}
}

func TestBuildArgsPackageModeTargetsDirectory(t *testing.T) {
	got := BuildArgs(pkgFixture)
	want := []string{"test", "-v", "-race", "./../fixtures/pkg1"}
	if !slices.Equal(got, want) {
		t.Errorf("BuildArgs = %v, want %v", got, want)
	}
}

func TestBuildArgsFileModeTargetsFile(t *testing.T) {
	got := BuildArgs(hangFixture)
	want := []string{"run", "./../fixtures/hang1/main.go"}
	if !slices.Equal(got, want) {
		t.Errorf("BuildArgs = %v, want %v", got, want)
	}
}

func TestRunPackageModeCompilesWholeDirectory(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go toolchain not on PATH")
	}
	res, err := pkgFixture.Run()
	if err != nil {
		t.Fatalf("package-mode run failed: %v\nstdout: %s\nstderr: %s", err, res.Out, res.Err)
	}
	if !strings.Contains(res.Out, "PASS") {
		t.Errorf("expected a passing test run, got stdout %q stderr %q", res.Out, res.Err)
	}
}

func TestBuildArgsModuleModeRunsInsideModule(t *testing.T) {
	got := BuildArgs(modFixture)
	want := []string{"test", "-v", "-race", "work"}
	if !slices.Equal(got, want) {
		t.Errorf("BuildArgs = %v, want %v", got, want)
	}
}

func TestRunModuleModePasses(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go toolchain not on PATH")
	}
	res, err := modFixture.Run()
	if err != nil {
		t.Fatalf("module-mode run failed: %v\nstdout: %s\nstderr: %s", err, res.Out, res.Err)
	}
	if !strings.Contains(res.Out, "PASS") {
		t.Errorf("expected a passing test run, got stdout %q stderr %q", res.Out, res.Err)
	}
}
