package report_test

import (
	"os/exec"
	"testing"

	"example.com/report"
)

func TestLine(t *testing.T) {
	if got, want := report.Line("apples", 12), "apples  12"; got != want {
		t.Errorf("Line = %q, want %q", got, want)
	}
}

// 只要 go.mod 列出了导入不需要的东西，或者遗漏了导入需要的东西，
// TestTidy 就会失败。
func TestTidy(t *testing.T) {
	out, err := exec.Command("go", "mod", "tidy", "-diff").CombinedOutput()
	if err != nil {
		t.Fatalf("go.mod does not match the imports:\n%s", out)
	}
}
