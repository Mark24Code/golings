// modules8
// email 通道在它的 init 函数中注册自己——但包的 init 只有在包属于
// 程序时才会运行。确保它在程序中，且不调用它的任何东西。

// I AM NOT DONE
package notify

import (
	"fmt"

	"example.com/notify/sender"
)

// Send 通过指定名称的通道投递 msg。
func Send(channel, to, msg string) (string, error) {
	f, ok := sender.Lookup(channel)
	if !ok {
		return "", fmt.Errorf("no sender registered for %q", channel)
	}
	return f(to, msg), nil
}
