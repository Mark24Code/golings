package main

// Greet 故意放在第二个文件里：包模式（package mode）的练习必须作为
// 整个目录一起编译，所以如果 runner 只把 main_test.go 传给 `go test`，
// 这里就会以 "undefined: Greet" 失败。
func Greet(name string) string {
	return "hello, " + name
}
