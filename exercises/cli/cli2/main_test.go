// cli2
// 用 FlagSet.Args 读取标志解析之后留下的位置参数。

// I AM NOT DONE
package main_test

import (
	"flag"
	"testing"
)

// firstArg 从 args 解析标志并返回第一个位置（非标志）参数，
// 没有时返回 ""——例如 ["-v", "build", "./..."] -> "build"。
func firstArg(args []string) string {
	fs := flag.NewFlagSet("cmd", flag.ContinueOnError)
	verbose := fs.Bool("v", false, "verbose output")
	_ = verbose
	// FIXME：解析 args，然后返回第一个位置参数。
	return ""
}

func TestFirstArg(t *testing.T) {
	if got := firstArg([]string{"-v", "build", "./..."}); got != "build" {
		t.Errorf("want \"build\", got %q", got)
	}
}

func TestFirstArgNone(t *testing.T) {
	if got := firstArg([]string{"-v"}); got != "" {
		t.Errorf("want \"\", got %q", got)
	}
}
