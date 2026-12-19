// Package play 将 golings 练习转换为 Go Playground 片段，并跟踪
// 目录链接到的分享 ID。
//
// 它产出两种形态，因为两个 playground 运行的东西不同：
//
//   - 单文件练习变成一个 `package main` 文件。go.dev 会运行它，
//     并在它声明了 TestXxx 且没有 main 时对它运行 `go test`。
//   - 多文件练习（capstone）变成一个带 go.mod 的 txtar 文件集。
//     go.dev 拒绝测试多文件片段（golang/go#77234），
//     因此它们链接到 goplay.tools，其浏览器内 WebAssembly
//     运行时确实可以运行它们。
//   - 模块练习变成其整棵目录树的 txtar，保留自己的 go.mod，
//     同样在 goplay.tools 打开。
//
// 两者都由同一个 playground 片段服务存储，因此一个分享 ID
// 可以在两个站点打开。
package play

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/madhank93/golings/golings/exercises"
)

// goVersion 是生成的 go.mod 请求的语言版本。它故意
// 低于两个 playground 提供的运行时，同时高于所有
// 练习使用的版本。
const goVersion = "1.24"

// LinksFile 保存分享 ID，以练习名为键。它被提交到仓库，
// 以便目录可以离线重新生成：刷新它是一个单独的、
// 需要网络的步骤（`mise run playground-links`）。
const LinksFile = "web/src/data/playground.json"

// Link 是一个练习的片段：ID、是否需要 WebAssembly
// 运行时，以及创建它时的源码哈希。哈希不再匹配
// 意味着练习已被编辑、片段已过期——目录会丢弃
// 该链接，而不是把学习者送到旧代码。
type Link struct {
	Hash string `json:"hash"`
	ID   string `json:"id"`
	Wasm bool   `json:"wasm,omitempty"`
	// Blocked 标记 playground 拒绝运行的片段：构建或运行
	// 超时，这是沙箱报告尝试网络调用的方式。目录会
	// 丢弃该链接，而不是指向一个只会一直超时的
	// 按钮。编译错误不算被阻止——练习故意以损坏
	// 状态发布，这种失败本身就是课程。
	Blocked bool `json:"blocked,omitempty"`
}

// Snippet 是为 playground 渲染的练习。
type Snippet struct {
	Source string
	// Wasm 标记多文件片段：只有 goplay.tools 的 WebAssembly
	// 运行时能运行它的测试。
	Wasm bool
}

// URL 是单文件片段打开的位置——官方 playground。
func URL(id string) string { return "https://go.dev/play/p/" + id }

// WasmURL 是当片段需要文件标签页和 WebAssembly
// 运行时时打开的位置。
func WasmURL(id string) string { return "https://goplay.tools/snippet/" + id }

// Build 为 playground 渲染练习。当源码无法读取或
// 其 package 子句不是 playground 接受的形式时，ok 为 false。
func Build(e exercises.Exercise) (Snippet, bool) {
	if e.NoPlay {
		return Snippet{}, false
	}
	if dir := e.ModuleDir(); dir != "" {
		src, ok := moduleTree(dir)
		return Snippet{Source: src, Wasm: true}, ok
	}
	files, err := filepath.Glob(filepath.Join(filepath.Dir(e.Path), "*.go"))
	if err != nil || len(files) == 0 {
		return Snippet{}, false
	}
	sort.Strings(files)
	if len(files) == 1 {
		src, ok := single(e.Path)
		return Snippet{Source: src}, ok
	}
	src, ok := fileset(files)
	return Snippet{Source: src, Wasm: true}, ok
}

// single 为 go.dev 重写单文件练习，go.dev 拒绝除 main
// 以外的任何包。测试文件是 `package main_test`，就
// playground 的单文件测试运行而言，它是同一个包。
func single(path string) (string, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	lines := strings.Split(string(data), "\n")
	for i, line := range lines {
		switch strings.TrimSpace(line) {
		case "package main":
			return string(data), true
		case "package main_test":
			lines[i] = "package main"
			return strings.Join(lines, "\n"), true
		}
	}
	return "", false
}

// fileset 将目录渲染为 txtar 片段。go.mod 使它成为
// 运行时能以自己名称测试的包，因此 capstone 保留
// 它教学的包，而不是被压平为 main。
func fileset(files []string) (string, bool) {
	pkg, ok := packageName(files[0])
	if !ok {
		return "", false
	}
	var b strings.Builder
	fmt.Fprintf(&b, "-- go.mod --\nmodule %s\n\ngo %s\n", pkg, goVersion)
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			return "", false
		}
		fmt.Fprintf(&b, "-- %s --\n%s\n", filepath.Base(f), strings.TrimRight(string(data), "\n"))
	}
	return b.String(), true
}

// moduleTree 将模块练习渲染为整棵目录树的 txtar 片段，
// 保留它自己的 go.mod：布局就是课程。goplay.tools 忽略
// go.work 且无法运行 `go mod vendor`，因此工作区和
// vendor 练习没有片段。
func moduleTree(dir string) (string, bool) {
	if _, err := os.Stat(filepath.Join(dir, "go.work")); err == nil {
		return "", false
	}
	var b strings.Builder
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "vendor" {
			return errVendored
		}
		if ext := filepath.Ext(p); ext != ".go" && ext != ".mod" {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		fmt.Fprintf(&b, "-- %s --\n%s\n", filepath.ToSlash(rel), strings.TrimRight(string(data), "\n"))
		return nil
	})
	return b.String(), err == nil
}

var errVendored = errors.New("vendored module")

func packageName(path string) (string, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	for _, line := range strings.Split(string(data), "\n") {
		if name, found := strings.CutPrefix(strings.TrimSpace(line), "package "); found {
			return strings.TrimSuffix(strings.TrimSpace(name), "_test"), true
		}
	}
	return "", false
}

// Hash 标识片段分享时所用的精确源码。
func Hash(src string) string {
	sum := sha256.Sum256([]byte(src))
	return hex.EncodeToString(sum[:])
}

// LoadLinks 读取 LinksFile，将不存在的文件视为空集合，
// 这样全新检出仍可生成（只是没有 playground 链接）。
func LoadLinks() (map[string]Link, error) {
	data, err := os.ReadFile(LinksFile)
	if os.IsNotExist(err) {
		return map[string]Link{}, nil
	}
	if err != nil {
		return nil, err
	}
	links := map[string]Link{}
	if err := json.Unmarshal(data, &links); err != nil {
		return nil, err
	}
	return links, nil
}

// SaveLinks 写入 LinksFile。json.Marshal 会对 map 键排序，
// 因此提交的文件在多次运行之间保持稳定。
func SaveLinks(links map[string]Link) error {
	out, err := json.MarshalIndent(links, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(LinksFile, append(out, '\n'), 0o644)
}

// LinkFor 返回练习存储的链接，当没有链接或
// 存储的链接来自不同源码时 ok=false。
func LinkFor(links map[string]Link, e exercises.Exercise) (Link, bool) {
	s, built := Build(e)
	if !built {
		return Link{}, false
	}
	l, found := links[e.Name]
	if !found || l.ID == "" || l.Hash != Hash(s.Source) {
		return Link{}, false
	}
	return l, true
}
