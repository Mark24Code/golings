// variables6
// 让我编译通过！
//
// 常量在声明后不能被重新赋值。

// I AM NOT DONE
package main

import "fmt"

const x = 10

func main() {
	fmt.Println(x)

	x = x + 1
	fmt.Println(x)
}
