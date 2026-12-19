// 从 logingest1 沿用，已经解答完成。请阅读，不要修改——
// 你正在处理的阶段是 store.go。

package logingest

import (
	"errors"
	"fmt"
	"slices"
	"time"
)

// ErrInvalidEvent 是每个校验失败都会包装的哨兵错误。调用方关心的是事件被
// 拒绝了，而不是哪个字段有错，因此它们用 errors.Is 匹配这一个值，同时被包
// 装的文本仍然指明出错的字段。
var ErrInvalidEvent = errors.New("invalid event")

// Levels 是该服务接受的封闭严重级别集合。
var Levels = []string{"debug", "info", "warn", "error"}

// Event 是网络上到达的单条日志。结构体标签就是第三阶段 JSON 处理器将要
// 解码进去的目标字段。
type Event struct {
	Source  string    `json:"source"`
	Level   string    `json:"level"`
	Message string    `json:"message"`
	At      time.Time `json:"at"`
}

// Validate 报告 e 是否格式正确；若不是，则返回一个包装了 ErrInvalidEvent
// 的错误。
//
// 当 Source 非空、Level 属于 Levels、Message 非空且 At 不是零值时，事件有效。
func (e Event) Validate() error {
	switch {
	case e.Source == "":
		return fmt.Errorf("%w: source is empty", ErrInvalidEvent)
	case !slices.Contains(Levels, e.Level):
		return fmt.Errorf("%w: level %q is not one of %v", ErrInvalidEvent, e.Level, Levels)
	case e.Message == "":
		return fmt.Errorf("%w: message is empty", ErrInvalidEvent)
	case e.At.IsZero():
		return fmt.Errorf("%w: at is the zero time", ErrInvalidEvent)
	}
	return nil
}
