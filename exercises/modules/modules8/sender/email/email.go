// Package email 注册 "email" 投递通道。它不导出任何东西：
// 程序通过导入它来选择启用。
package email

import "example.com/notify/sender"

func init() {
	sender.Register("email", func(to, msg string) string {
		return "mailed " + to + ": " + msg
	})
}
