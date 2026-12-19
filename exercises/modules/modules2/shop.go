// modules2
// 导入路径是 go.mod 中的模块路径加上包在模块内的目录。
// Checkout 需要 ./cart 中的 cart 包——
// 修正导入，让工具链能够找到它。

// I AM NOT DONE
package shop

import "cart"

// Shipping 是加到每个订单上的固定费用，单位为分。
const Shipping = 500

// Checkout 返回订单总额（单位为分），包含运费。
func Checkout(prices ...int) int {
	return cart.Total(prices...) + Shipping
}
