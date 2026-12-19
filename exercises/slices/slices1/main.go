// slices1
// 让我编译通过！
//
// 用 make 创建一个切片，给出它的元素类型。

// I AM NOT DONE
package main

import "fmt"

func main() {
	a := make(, 3, 10) // 试试不同的长度和容量
	fmt.Println("length of 'a':", len(a))
	fmt.Println("capacity of 'a':", cap(a))
}
