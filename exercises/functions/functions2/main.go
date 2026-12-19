// functions2
// 让我编译通过！
//
// 函数参数必须声明它们的类型。

// I AM NOT DONE
package main

import "fmt"

func main() {
	callMe(10)
}

func callMe(num) {
	for n := 0; n <= num; n++ {
		fmt.Printf("Num is %d\n", n)
	}
}
