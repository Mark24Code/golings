// generics1
// 让我编译通过！
//
// 编写一个适用于任意类型的函数。

// I AM NOT DONE
package main

import "fmt"

func main() {
	print("Hello, World!")
	print(42)
}

func print(value) {
	fmt.Println(value)
}
