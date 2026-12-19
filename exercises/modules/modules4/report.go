// modules4
// internal/ 目录内的包只能被以 internal 的父目录为根的代码导入。
// money 位于 ledger/internal/，所以只有 ledger 可以使用它。
// 改为通过 ledger 的公共 API 来格式化余额。

// I AM NOT DONE
package bank

import "example.com/bank/ledger/internal/money"

// Statement 返回打印在对账单底部的余额行。
func Statement(cents int) string {
	return "Balance: " + money.Dollars(cents)
}
