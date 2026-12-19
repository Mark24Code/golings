package exercises

import "testing"

func TestStatusString(t *testing.T) {
	cases := map[Status]string{
		StatusPending:  "Pending",
		StatusFailing:  "Failing",
		StatusLintFail: "LintFail",
		StatusDone:     "Done",
	}
	for s, want := range cases {
		if got := s.String(); got != want {
			t.Errorf("Status(%d).String() = %q, want %q", int(s), got, want)
		}
	}
}

// 不存在 / 无法编译的练习必须报告 StatusFailing（Verify 总是运行
// 练习，而不是根据标记短路）。
func TestVerifyMissingFails(t *testing.T) {
	e := Exercise{Name: "ghost", Path: "does/not/exist/main.go", Mode: "compile"}
	status, _ := e.Verify()
	if status != StatusFailing {
		t.Errorf("want StatusFailing for missing file, got %v", status)
	}
}
