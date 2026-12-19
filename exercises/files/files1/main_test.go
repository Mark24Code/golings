// files1 — 读写文件
// os.WriteFile 和 os.ReadFile 一次调用就能完成整文件 I/O。
//（测试使用 t.TempDir()，一个会自动清理的临时目录。）

// I AM NOT DONE
package main_test

import (
	"os"
	"path/filepath"
	"testing"
)

// saveAndLoad 将 content 写入 path，然后读回来并返回。
func saveAndLoad(path, content string) (string, error) {
	// FIXME：将 content 写入 path，然后读回来（os.WriteFile / os.ReadFile）。
	return "", nil
}

func TestSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "note.txt")
	got, err := saveAndLoad(path, "hello files")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "hello files" {
		t.Errorf("want %q, got %q", "hello files", got)
	}
}
