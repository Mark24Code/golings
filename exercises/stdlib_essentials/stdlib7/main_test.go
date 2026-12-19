// stdlib7 — encoding/json omitzero
// `omitempty` 比 Go 类型系统的大部分历史都古老：它会省略空字符串、零值数字、
// false 以及 nil/空的集合——但结构体对它来说永远不是“空”的，所以零值
// time.Time 仍会被封送。Go 1.24 新增了 `omitzero`，它会询问类型自身是否为
// 零值。

// I AM NOT DONE
package main_test

import (
	"encoding/json"
	"testing"
	"time"
)

// 当 At 从未设置时，Event 应完全省略 At。
type Event struct {
	Name string `json:"name"`
	// FIXME：omitempty 无法省略零值结构体，所以这里会输出
	// "at":"0001-01-01T00:00:00Z"。切换选项，让零值时间被省略。
	At time.Time `json:"at,omitempty"`
}

func encodeEvent(e Event) (string, error) {
	data, err := json.Marshal(e)
	return string(data), err
}

func TestEncodeEventUnset(t *testing.T) {
	got, err := encodeEvent(Event{Name: "launch"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := `{"name":"launch"}`; got != want {
		t.Errorf("want %s, got %s", want, got)
	}
}

func TestEncodeEventSet(t *testing.T) {
	at := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	got, err := encodeEvent(Event{Name: "launch", At: at})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := `{"name":"launch","at":"2026-03-01T12:00:00Z"}`; got != want {
		t.Errorf("want %s, got %s", want, got)
	}
}
