// logingest1
// 这个 capstone 分八个阶段构建同一个程序：一个并发的 HTTP 日志摄取服务。
// 第一阶段是数据模型——即后续每个阶段都要校验、存储、提供、批处理、记录日志
// 并进行性能分析的 Event。
//
// 这是第一个横跨多个文件的练习。实现放在这里，测试就在旁边，golings 编译的
// 是整个目录而不是单个文件。只修改 FIXME 指出的部分。

// I AM NOT DONE
package logingest

import (
	"errors"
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
	// FIXME：对格式正确的事件返回 nil，对格式错误的事件返回一个（a）满足
	// errors.Is(err, ErrInvalidEvent) 且（b）在其文本中指明出错字段的错误。
	// 使用 %w 包装：
	//
	//	return fmt.Errorf("%w: source is empty", ErrInvalidEvent)
	//
	// 你需要导入 "fmt"，以及用于 slices.Contains 的 "slices"。
	// 目前所有事件都会被接受，因此拒绝相关的测试会失败。
	return nil
}
