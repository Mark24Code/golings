// logingest7
// 第七阶段是文本摄取路径：无法使用 JSON 的代理改为发送竖线分隔的行。
// 解析不受信任的文本正是 panic 的滋生地，因此这也是模糊测试大显身手的
// 地方——下面的测试文件断言一个不变量，并让模糊测试器去寻找破坏它的输入。

// I AM NOT DONE
package logingest

import "time"

// LineSeparator 分隔纯文本日志行的各个字段。
const LineSeparator = "|"

// ParseLine 解析形如
//
//	source|level|message
//
// 的行，生成一个时间戳为 at 的 Event。每个字段两端的空格都会被去掉。
// message 是第二个分隔符之后的所有内容，因此它本身也可以包含分隔符。
//
// 字段数量不是三个的行，或者产生的 Event 被 Validate 拒绝的行，都会返回
// 包装了 ErrInvalidEvent 的错误。无论传入什么，ParseLine 永远不会 panic。
func ParseLine(line string, at time.Time) (Event, error) {
	// FIXME：实现解析。
	//
	// 使用 strings.SplitN(line, LineSeparator, 3)——不要用 strings.Split。
	// n=3 的 SplitN 将结果限制为三部分，这既保留了消息内部的分隔符，又给了
	// 你一个可以检查的长度。对任意输入使用普通 Split 之后直接访问 parts[2]，
	// 你就写出了一个 panic："a|b" 只拆成两部分，索引越界。
	//
	// 然后：
	//   - 如果 len(parts) != 3，返回一个包装了 ErrInvalidEvent 的错误，
	//   - 用三个去掉空格的字段加上 at 构建 Event，
	//   - 运行 e.Validate()，如果事件格式错误则返回它的错误，
	//   - 否则返回该事件和 nil。
	//
	// 你需要导入 "fmt" 和 "strings"。
	//
	// 目前这里接受所有输入并返回零值 Event，模糊测试会立即捕获这一点：
	// 它会对不是有效事件的输入报告成功。
	return Event{}, nil
}
