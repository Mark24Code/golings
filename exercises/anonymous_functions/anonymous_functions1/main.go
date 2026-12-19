// anonymous functions1
// 让我编译通过！
//
// 向匿名函数传递一个参数。

// I AM NOT DONE
package main

import "fmt"

func main() {

	func(name string) {
		fmt.Printf("Hello %s", name)
	}()

}
