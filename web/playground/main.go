// Command playground 刷新目录链接到的 Go Playground 分享 ID。
// 它需要与 play.golang.org 通信，因此这是一个手动步骤——绝不
// 属于必须离线工作的站点构建：在编辑练习后运行它并
// 提交 web/src/data/playground.json。
//
//	go run ./web/playground            # 分享发生变化的练习
//	go run ./web/playground -force     # 重新分享所有练习
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/madhank93/golings/golings/exercises"
	"github.com/madhank93/golings/web/internal/play"
)

// shareURL 故意不是 go.dev/_/share：那个前端会重新编码
// 正文并存储一个被破坏的片段。两个主机写入同一个片段
// 存储，因此这里创建的 ID 可以在 go.dev/play/p/<id> 打开。
const shareURL = "https://play.golang.org/share"

// compileURL 像点击运行按钮那样运行片段。探测是唯一
// 能将故意失败的练习与沙箱完全无法运行的练习区分开来
// 的东西。
const compileURL = "https://go.dev/_/compile"

const infoFile = "info.toml"

func main() {
	force := flag.Bool("force", false, "re-share every exercise, ignoring the stored hashes")
	flag.Parse()

	if err := run(*force); err != nil {
		fmt.Fprintln(os.Stderr, "playground:", err)
		os.Exit(1)
	}
}

func run(force bool) error {
	exs, err := exercises.List(infoFile)
	if err != nil {
		return err
	}
	links, err := play.LoadLinks()
	if err != nil {
		return err
	}

	var kept, shared, skipped []string
	for _, e := range exs {
		snip, ok := play.Build(e)
		if !ok {
			delete(links, e.Name)
			skipped = append(skipped, e.Name)
			continue
		}
		hash := play.Hash(snip.Source)
		if l, found := links[e.Name]; found && l.ID != "" && l.Hash == hash && !force {
			kept = append(kept, e.Name)
			continue
		}
		id, err := share(snip.Source)
		if err != nil {
			return fmt.Errorf("%s: %w", e.Name, err)
		}
		link := play.Link{Hash: hash, ID: id, Wasm: snip.Wasm}
		// go.dev 完全无法运行多文件片段，因此在那里探测一个
		// 证明不了什么：wasm 片段在 goplay.tools 打开。
		if !snip.Wasm {
			stuck, err := blocked(snip.Source)
			if err != nil {
				return fmt.Errorf("%s: %w", e.Name, err)
			}
			link.Blocked = stuck
		}
		links[e.Name] = link
		shared = append(shared, e.Name)
		target := play.URL(id)
		if snip.Wasm {
			target = play.WasmURL(id)
		}
		note := ""
		if link.Blocked {
			note = "  (the playground cannot run it — no link)"
		}
		fmt.Printf("shared %-14s %s%s\n", e.Name, target, note)
	}

	if err := play.SaveLinks(links); err != nil {
		return err
	}
	fmt.Printf("\n%d unchanged, %d shared, %d without a snippet%s\n",
		len(kept), len(shared), len(skipped), listing(skipped))
	fmt.Println("regenerate the catalog to pick the ids up: mise run gen-site")
	return nil
}

func listing(names []string) string {
	if len(names) == 0 {
		return ""
	}
	return " (" + strings.Join(names, " ") + ")"
}

// share 发布一个片段并读回它。读回不是偏执：一次
// 默默存储重新编码源码的分享仍会返回一个看起来有效的
// ID，而发现它的唯一方法就是获取片段。
func share(src string) (string, error) {
	id, err := post(src)
	if err != nil {
		return "", err
	}
	got, err := fetch(id)
	if err != nil {
		return "", err
	}
	if got != src {
		return "", fmt.Errorf("snippet %s does not match the source it was shared from", id)
	}
	return id, nil
}

func post(src string) (string, error) {
	var last error
	for attempt := range 3 {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt) * 2 * time.Second)
		}
		resp, err := http.Post(shareURL, "text/plain", strings.NewReader(src))
		if err != nil {
			last = err
			continue
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			last = err
			continue
		}
		if resp.StatusCode != http.StatusOK {
			last = fmt.Errorf("share: %s: %s", resp.Status, bytes.TrimSpace(body))
			continue
		}
		id := string(bytes.TrimSpace(body))
		if id == "" {
			last = fmt.Errorf("share returned an empty id")
			continue
		}
		return id, nil
	}
	return "", last
}

func fetch(id string) (string, error) {
	resp, err := http.Get(play.URL(id) + ".go")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("fetch %s: %s", id, resp.Status)
	}
	body, err := io.ReadAll(resp.Body)
	return string(body), err
}

// blocked 报告 playground 是否拒绝运行片段。只有
// 构建或运行超时才算。这些超时是间歇性的，因此只有
// 每次尝试都超时时片段才被称为 blocked；一次干净的运行
// 就证明它可运行。
func blocked(src string) (bool, error) {
	var last error
	for attempt := range 3 {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt) * 2 * time.Second)
		}
		out, err := compile(src)
		if err != nil {
			last = err
			continue
		}
		if !timedOut(out) {
			return false, nil
		}
		last = nil
	}
	if last != nil {
		return false, last
	}
	return true, nil
}

// result 是此命令读取的 playground 编译响应的一部分。
type result struct {
	Errors string
	Events []struct {
		Message string
	}
}

func compile(src string) (result, error) {
	form := url.Values{"version": {"2"}, "body": {src}, "withVet": {"false"}}
	resp, err := http.PostForm(compileURL, form)
	if err != nil {
		return result{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return result{}, fmt.Errorf("compile: %s", resp.Status)
	}
	var out result
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return result{}, err
	}
	return out, nil
}

// timedOut 区分沙箱放弃与练习失败。构建超时
// 是 playground 对不愿发起的网络调用返回的结果；运行时间
// 太长则是从另一侧看到的同一种拒绝。
func timedOut(r result) bool {
	if strings.Contains(r.Errors, "timeout running go build") {
		return true
	}
	for _, ev := range r.Events {
		if strings.Contains(ev.Message, "process took too long") {
			return true
		}
	}
	return false
}
