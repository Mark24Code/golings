// Package app 欢迎访客。
package app

import "example.com/greet"

// Welcome 是前台显示的那行话。
func Welcome(name string) string {
	return greet.Formal(name)
}
