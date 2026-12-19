// mock1
// spy 是一种记录它如何被调用的测试替身，因此你可以对它进行断言。

// I AM NOT DONE
package main_test

import "testing"

// Notifier 把消息发送到某处（邮件、Slack 等）。
type Notifier interface {
	Notify(msg string)
}

// Alert 在 temp 超过 threshold 时发出通知，否则保持静默。
func Alert(n Notifier, temp, threshold int) {
	// FIXME：只在温度高于阈值时通知。
}

// spyNotifier 记录每一次被要求发送的消息。
type spyNotifier struct{ messages []string }

func (s *spyNotifier) Notify(msg string) { s.messages = append(s.messages, msg) }

func TestAlertFiresWhenTooHot(t *testing.T) {
	spy := &spyNotifier{}
	Alert(spy, 30, 25)
	if len(spy.messages) != 1 || spy.messages[0] != "too hot" {
		t.Errorf("want one \"too hot\" notification, got %v", spy.messages)
	}
}

func TestAlertSilentWhenCool(t *testing.T) {
	spy := &spyNotifier{}
	Alert(spy, 20, 25)
	if len(spy.messages) != 0 {
		t.Errorf("want no notifications, got %v", spy.messages)
	}
}
