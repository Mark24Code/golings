package logingest

import (
	"errors"
	"strings"
	"testing"
	"time"
)

var parseAt = time.Date(2026, 8, 7, 12, 0, 0, 0, time.UTC)

func TestParseLineAcceptsWellFormedLines(t *testing.T) {
	cases := []struct {
		name string
		line string
		want Event
	}{
		{
			name: "plain",
			line: "api|info|request served",
			want: Event{Source: "api", Level: "info", Message: "request served", At: parseAt},
		},
		{
			name: "surrounding spaces are trimmed",
			line: "  api | warn |  disk filling up  ",
			want: Event{Source: "api", Level: "warn", Message: "disk filling up", At: parseAt},
		},
		{
			name: "separators inside the message are kept",
			line: "api|error|read failed|retrying|giving up",
			want: Event{Source: "api", Level: "error", Message: "read failed|retrying|giving up", At: parseAt},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseLine(tc.line, parseAt)
			if err != nil {
				t.Fatalf("ParseLine(%q) = error %v, want an event", tc.line, err)
			}
			if got != tc.want {
				t.Errorf("ParseLine(%q) =\n\t%+v\nwant\n\t%+v", tc.line, got, tc.want)
			}
		})
	}
}

func TestParseLineRejectsMalformedLines(t *testing.T) {
	cases := []struct {
		name string
		line string
	}{
		{"empty", ""},
		{"one field", "api"},
		{"two fields", "api|info"},
		{"empty source", "|info|hello"},
		{"empty message", "api|info|"},
		{"unknown level", "api|trace|hello"},
		{"only separators", "||"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseLine(tc.line, parseAt)
			if err == nil {
				t.Fatalf("ParseLine(%q) = nil error, want an error", tc.line)
			}
			if !errors.Is(err, ErrInvalidEvent) {
				t.Errorf("ParseLine(%q) error %v does not wrap ErrInvalidEvent", tc.line, err)
			}
		})
	}
}

// FuzzParseLine 断言两个不变量而不是具体的输出，这正是它可以被模糊测试的
// 原因：模糊测试器自己发明输入，因此没有期望值可以比较——只有对每个输入都
// 必须成立的性质。
//
//  1. ParseLine 永不 panic。
//  2. 当它报告成功时，它返回的事件确实是有效的。
//
// 用 `go test` 运行种子语料，或者用 `go test -fuzz=FuzzParseLine` 去寻找
// 反例。
func FuzzParseLine(f *testing.F) {
	f.Add("api|info|request served")
	f.Add("")
	f.Add("api")
	f.Add("api|info")
	f.Add("|||")
	f.Add("api|info|msg|with|pipes")
	f.Add("  api  |  debug  |  spaced  ")

	f.Fuzz(func(t *testing.T, line string) {
		// 不变量 1 隐式成立：这里的 panic 会使模糊测试目标失败，并且出错的
		// 输入会被写入 testdata/fuzz 以便重放。
		e, err := ParseLine(line, parseAt)
		if err != nil {
			return
		}
		// 不变量 2：成功必须意味着真正有效的事件。
		if vErr := e.Validate(); vErr != nil {
			t.Errorf("ParseLine(%q) reported success but returned an invalid event: %v", line, vErr)
		}
		// 成功的解析不能凭空捏造或丢失内容。
		if strings.TrimSpace(e.Source) != e.Source {
			t.Errorf("ParseLine(%q) left untrimmed whitespace in source %q", line, e.Source)
		}
	})
}

// BenchmarkParseLine 使用 b.Loop（Go 1.24），它取代了旧的
// `for i := 0; i < b.N; i++` 形式。用 `go test -bench=.` 运行它。
func BenchmarkParseLine(b *testing.B) {
	const line = "api|info|request served in 12ms"
	for b.Loop() {
		if _, err := ParseLine(line, parseAt); err != nil {
			b.Fatalf("ParseLine: %v", err)
		}
	}
}
