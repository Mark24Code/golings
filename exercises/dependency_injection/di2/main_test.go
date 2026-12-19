// di2
// 通过小接口注入行为，使依赖时间的代码可被测试。

// I AM NOT DONE
package main_test

import (
	"testing"
	"time"
)

// Clock 报告当前时间。真实代码使用系统时钟；测试注入固定时钟。
type Clock interface {
	Now() time.Time
}

// Greeting 在中午之前返回 "Good morning"，否则返回 "Good evening"，
// 时间从注入的时钟读取。
func Greeting(c Clock) string {
	// FIXME：根据 c.Now() 报告的小时选择问候语（中午之前是早晨）。
	return ""
}

// fixedClock 是一个测试替身，其 Now() 总是返回同一时间。
type fixedClock struct{ t time.Time }

func (f fixedClock) Now() time.Time { return f.t }

func TestGreetingMorning(t *testing.T) {
	c := fixedClock{t: time.Date(2020, 1, 1, 9, 0, 0, 0, time.UTC)}
	if got := Greeting(c); got != "Good morning" {
		t.Errorf("want \"Good morning\", got %q", got)
	}
}

func TestGreetingEvening(t *testing.T) {
	c := fixedClock{t: time.Date(2020, 1, 1, 20, 0, 0, 0, time.UTC)}
	if got := Greeting(c); got != "Good evening" {
		t.Errorf("want \"Good evening\", got %q", got)
	}
}
