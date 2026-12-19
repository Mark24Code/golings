// primitive_types5
// 让我编译通过！
//
// 使用 Go 真实的数值类型名。

// I AM NOT DONE
package main

import "fmt"

func main() {
	var n1 integer = 101
	if n1 > 100 {
		fmt.Println("It is a big number")
	} else {
		fmt.Println("Not a big number at all")
	}

	var n2 float = 0.99
	fmt.Println(n2)
}
