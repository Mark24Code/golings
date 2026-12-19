// stdlib1 — encoding/json
// 结构体字段标签控制（解）封送时使用的 JSON 键名。
// 添加标签，让 JSON 键映射到结构体字段上。

// I AM NOT DONE
package main_test

import (
	"encoding/json"
	"testing"
)

// User 应能解码像 {"full_name":"alice","user_age":30} 这样的 JSON。
// （JSON 匹配不区分大小写，所以这里需要标签，因为这些键的差异不止大小写。）
type User struct {
	// FIXME：添加结构体标签，把 JSON 键映射到字段上。
	Name string
	Age  int
}

func parseUser(data []byte) (User, error) {
	var u User
	err := json.Unmarshal(data, &u)
	return u, err
}

func TestParseUser(t *testing.T) {
	u, err := parseUser([]byte(`{"full_name":"alice","user_age":30}`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if u.Name != "alice" {
		t.Errorf("want Name alice, got %q", u.Name)
	}
	if u.Age != 30 {
		t.Errorf("want Age 30, got %d", u.Age)
	}
}
