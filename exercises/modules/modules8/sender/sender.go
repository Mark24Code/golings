// Package sender 是投递通道的注册表。通道包在各自的 init 函数中把
// 自己添加进来，就像 database/sql 驱动那样。
package sender

// Func 向收件人投递 msg 并描述它做了什么。
type Func func(to, msg string) string

var registry = map[string]Func{}

// Register 使通道以 name 名称可用。
func Register(name string, f Func) { registry[name] = f }

// Lookup 返回以 name 注册的通道。
func Lookup(name string) (Func, bool) {
	f, ok := registry[name]
	return f, ok
}
