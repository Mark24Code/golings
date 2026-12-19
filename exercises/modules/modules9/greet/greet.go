// Package greet 构造问候语。这份本地副本添加了 Formal，而已发布的
// v1.0.0 还没有它。
package greet

// Formal 礼貌地向某人问候。
func Formal(name string) string {
	return "Good day, " + name + "."
}
