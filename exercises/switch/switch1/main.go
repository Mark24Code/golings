// switch1
// 让我编译通过！
//
// 对变量进行 switch，而不是使用裸值。

// I AM NOT DONE
package main

import "fmt"

func main() {
	status := "open"
	switch {
	case "open":
		fmt.Println("status is open")
	case "closed":
		fmt.Println("status is closed")
	}
}
