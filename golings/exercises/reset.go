package exercises

import (
	"fmt"
	"os/exec"
)

// Reset 使用 git 将练习恢复到已提交（发布时的、故意损坏的）状态：
// 单个练习文件，或包模式练习的整个目录。
// 要求仓库是 git 检出且目标已提交。
func Reset(e Exercise) error {
	target := Target(e)
	cmd := exec.Command("git", "checkout", "HEAD", "--", target)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("对 %s 执行 git checkout 失败：%w：%s", target, err, out)
	}
	return nil
}
