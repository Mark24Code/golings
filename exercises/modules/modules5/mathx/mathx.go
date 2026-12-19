// Package mathx 是一个包含数字辅助函数的小模块。
package mathx

// Mean 返回 xs 的算术平均值，没有值时返回 0。
func Mean(xs ...float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	sum := 0.0
	for _, x := range xs {
		sum += x
	}
	return sum / float64(len(xs))
}
