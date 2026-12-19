// Package hello 是尽可能小的模块：根目录下只有一个包。
package hello

// Greeting 返回一句友好的问候。
func Greeting(name string) string {
	return "hello, " + name
}
