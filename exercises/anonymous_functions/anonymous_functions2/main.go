// anonymous functions2
// 让我编译通过！
//
// 匹配闭包的签名并使用它的参数。

// I AM NOT DONE
package main

import "fmt"

func main() {
	var sayBye func(name string)

	sayBye = func() {
		fmt.Printf("Bye %s", n)
	}
}
