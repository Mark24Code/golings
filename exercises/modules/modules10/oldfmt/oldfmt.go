// Package oldfmt 是 report 在 table 取代它之前使用的格式化器。
package oldfmt

// Row 用竖线连接各个单元格。
func Row(cells ...string) string {
	out := ""
	for i, c := range cells {
		if i > 0 {
			out += "|"
		}
		out += c
	}
	return out
}
