// Package units 在度量体系之间转换。该模块的第 2 版返回转换后的值
// 及其单位符号。
package units

// CToF 将摄氏度转换为华氏度。
func CToF(c float64) (float64, string) {
	return c*9/5 + 32, "°F"
}
