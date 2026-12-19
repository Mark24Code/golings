package main

import (
	"fmt"
	"runtime"

	"github.com/madhank93/golings/golings/cmd"
)

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	cmd.Execute(BuildVersion(version, commit, date))
}

func BuildVersion(version, commit, date string) string {
	result := version
	if commit != "" {
		result = fmt.Sprintf("%s\n提交: %s", result, commit)
	}
	if date != "" {
		result = fmt.Sprintf("%s\n构建于: %s", result, date)
	}
	result = fmt.Sprintf("%s\ngoos: %s\ngoarch: %s", result, runtime.GOOS, runtime.GOARCH)

	return result
}
