// modules11
// 该模块对其依赖进行了 vendoring：vendor/ 保存了它需要的每个模块的副本，
// 构建从那里读取而不是从模块缓存读取。
// 有人在 go.mod 中添加了 slug 依赖却没有刷新 vendor/，
// 现在构建拒绝运行。让 vendor/ 重新与 go.mod 保持一致。

// I AM NOT DONE
package blog

import "example.com/slug"

// Permalink 是一篇文章发布时使用的路径。
func Permalink(title string) string {
	return "/posts/" + slug.Make(title)
}
