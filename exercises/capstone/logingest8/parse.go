// 从前面的阶段沿用，已经解答完成。请阅读，不要修改。
package logingest

import (
	"fmt"
	"strings"
	"time"
)

// LineSeparator 分隔纯文本日志行的各个字段。
const LineSeparator = "|"

// ParseLine 解析 "source|level|message" 形式的行，生成一个时间戳为 at 的
// Event。它永远不会 panic。
func ParseLine(line string, at time.Time) (Event, error) {
	parts := strings.SplitN(line, LineSeparator, 3)
	if len(parts) != 3 {
		return Event{}, fmt.Errorf("%w: want %d fields separated by %q, got %d",
			ErrInvalidEvent, 3, LineSeparator, len(parts))
	}

	e := Event{
		Source:  strings.TrimSpace(parts[0]),
		Level:   strings.TrimSpace(parts[1]),
		Message: strings.TrimSpace(parts[2]),
		At:      at,
	}
	if err := e.Validate(); err != nil {
		return Event{}, err
	}
	return e, nil
}
