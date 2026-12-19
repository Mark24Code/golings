// mapspkg1
// maps 包（Go 1.21+）提供了整映射操作的辅助函数。maps.Clone
// 返回独立的浅拷贝——不同于赋值映射值，那里两个
// 名字指向同一个底层映射，通过其中一个写入会被
// 另一个看到。

// I AM NOT DONE
package main_test

import "testing"

// withDefault 返回 settings 的副本并加上 "theme"，而不修改
// 调用者的映射。
func withDefault(settings map[string]string) map[string]string {
	// FIXME：`cp := settings` 不会复制映射——两个名字指向同一个
	// 映射，所以 cp["theme"]=... 会修改调用者的原始映射。将其替换为
	// cp := maps.Clone(settings)（添加 import "maps"）。
	cp := settings
	cp["theme"] = "dark"
	return cp
}

func TestWithDefault(t *testing.T) {
	original := map[string]string{"lang": "en"}
	withDefault(original)
	if _, leaked := original["theme"]; leaked {
		t.Error("withDefault must not modify the caller's map; use maps.Clone")
	}
}
