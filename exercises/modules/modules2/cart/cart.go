// Package cart 对购物车里的内容求和。
package cart

// Total 返回价格之和，单位为分。
func Total(prices ...int) int {
	sum := 0
	for _, p := range prices {
		sum += p
	}
	return sum
}
