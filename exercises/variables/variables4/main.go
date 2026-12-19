// variables4
// 让我编译通过！
//
// 看看块中用新类型重用同一个名字会发生什么。

// I AM NOT DONE
package main

import "fmt"

func main() {
	x := "TEN" // 不要修改这一行
	fmt.Printf("x has the value %s\n", x)

	if true {
		x = 1
		fmt.Println(x + 1)
	}

	fmt.Println(x)
}
