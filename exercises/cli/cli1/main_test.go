// cli1
// 用 flag 包解析命令行标志。

// I AM NOT DONE
package main_test

import (
	"flag"
	"testing"
)

// parseGreeting 解析形如 ["-name", "Go", "-count", "3"] 的 args，并返回
// name 和 count 标志的值。使用 FlagSet（而不是全局的 flag 函数）
// 可以保持可测试性。
func parseGreeting(args []string) (string, int) {
	fs := flag.NewFlagSet("greet", flag.ContinueOnError)
	// FIXME：定义 name 和 count 标志，解析 args，并返回它们的值。
	_ = fs
	return "", 0
}

func TestParseGreeting(t *testing.T) {
	name, count := parseGreeting([]string{"-name", "Go", "-count", "3"})
	if name != "Go" || count != 3 {
		t.Errorf("want (Go, 3), got (%q, %d)", name, count)
	}
}

func TestParseGreetingDefaults(t *testing.T) {
	name, count := parseGreeting(nil)
	if name != "world" || count != 1 {
		t.Errorf("want (world, 1), got (%q, %d)", name, count)
	}
}
