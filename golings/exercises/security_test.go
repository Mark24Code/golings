package exercises

import "testing"

func TestValidatePath(t *testing.T) {
	valid := []string{
		"exercises",
		"exercises/variables/variables1/main.go",
		"exercises/a/b/c/main_test.go",
	}
	for _, p := range valid {
		if err := validatePath(p); err != nil {
			t.Errorf("validatePath(%q) = %v; want nil", p, err)
		}
	}

	invalid := []string{
		"",                           // 空
		"/etc/passwd",                // 绝对路径
		"../secrets/main.go",         // 向上遍历
		"exercises/../../etc/passwd", // 逃出根目录的遍历
		"exercises/./variables1",     // 非规范形式
		"notexercises/main.go",       // 根目录之外
		"foo/exercises/main.go",      // 根目录不是前缀
	}
	for _, p := range invalid {
		if err := validatePath(p); err == nil {
			t.Errorf("validatePath(%q) = nil; want error", p)
		}
	}
}
