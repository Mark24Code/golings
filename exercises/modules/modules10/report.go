// Package report 打印一份库存摘要。
package report

import (
	"strconv"

	"example.com/table"
)

// Line 渲染摘要中的一项。
func Line(item string, count int) string {
	return table.Row(item, strconv.Itoa(count), 8)
}
