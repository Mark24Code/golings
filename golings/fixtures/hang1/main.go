// hang1 是 runner 超时/取消测试用的 fixture：它永远不会退出。
// 它也不会派生子进程，所以直接杀掉子进程其实就够了——这里的进程组行为
// 是 `go run` 本身额外带来的。
package main

import "time"

func main() {
	for {
		time.Sleep(time.Hour)
	}
}
