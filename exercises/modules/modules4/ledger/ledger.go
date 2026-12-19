// Package ledger 是该银行处理余额的公共 API。
package ledger

import "example.com/bank/ledger/internal/money"

// Format 渲染以分为单位的余额，包含透支的情况。
func Format(cents int) string {
	if cents < 0 {
		return "-" + money.Dollars(-cents)
	}
	return money.Dollars(cents)
}
