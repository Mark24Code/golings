// Package countdown 负责发射火箭。
package countdown

import "strconv"

// From 从 n 倒数到 1，然后大喊。
func From(n int) []string {
	out := make([]string, 0, n+1)
	for i := range n {
		out = append(out, strconv.Itoa(n-i))
	}
	return append(out, "liftoff!")
}
