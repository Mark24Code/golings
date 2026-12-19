// modules3
// 只有以大写字母开头的名字在包外可见。测试位于独立的包 temp_test 中，
// 所以它们看到的正是任何其他导入者会看到的内容。导出它们使用的东西。

// I AM NOT DONE
package temp

// Reading 是一次温度计采样。
type Reading struct {
	celsius float64
}

// fahrenheit 为显示而转换一次读数。
func fahrenheit(r Reading) float64 {
	return r.celsius*9/5 + 32
}
