// Package money 格式化金额。它对 ledger 来说是内部的：只有 ledger/ 下的代码
// 可以导入它。
package money

import "fmt"

// Dollars 把非负的分金额格式化为美元。
func Dollars(cents int) string {
	return fmt.Sprintf("$%d.%02d", cents/100, cents%100)
}
