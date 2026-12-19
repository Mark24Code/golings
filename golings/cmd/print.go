package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"

	"github.com/fatih/color"
	"github.com/madhank93/golings/golings/exercises"
	"github.com/madhank93/golings/golings/ui"
)

func PrintHint(infoFile string) {
	ClearScreen()
	exercise, err := exercises.NextPending(infoFile)
	if err != nil {
		color.Red("找不到下一个练习")
	}
	color.Yellow(exercise.Hint)
}

func PrintList(infoFile string) {
	ClearScreen()
	exs, err := exercises.List(infoFile)
	if err != nil {
		color.Red("列出练习失败")
	}
	ui.PrintList(os.Stdout, exs)
}

func RunNextExercise(infoFile string) {
	ClearScreen()

	progress, done, total, err := exercises.Progress(infoFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	} else {
		color.Blue("进度：%d/%d (%.2f%%)\n\n", done, total, progress*100)
	}

	if done == total {
		color.Green("恭喜！！\n")
		color.Green("你已完成当前全部 %d 个练习。", total)
		color.Blue("如果你喜欢这个 Go 入门练习项目，")
		color.Blue("欢迎给 GitHub 仓库点个星")
		color.White("> https://github.com/madhank93/golings <\n\n\n")

		color.Yellow("要退出练习，请输入 `exit` 并回车：")

		return
	}

	exercise, err := exercises.NextPending(infoFile)
	if err != nil {
		color.Red("找不到下一个练习")
	}

	result, err := exercise.Run()
	if err != nil {
		color.Cyan("练习 %s 编译失败\n\n", result.Exercise.Path)
		color.White("请查看下面的输出：\n\n")
		color.Red(result.Err)
		color.Red(result.Out)
		color.Yellow("如果卡住了，可以运行 `golings hint %s` 获取提示", result.Exercise.Name)
	} else {
		color.Green("恭喜！\n\n")
		color.Green("以下是你的程序输出：\n\n")
		color.Cyan(result.Out)
		if result.Exercise.State() == exercises.Pending {
			color.White("请从文件中移除 'I AM NOT DONE' 以继续\n")
			color.Red("练习仍处于待完成状态")
		}
	}
}

func ClearScreen() {
	if runtime.GOOS == "windows" {
		cmd := exec.Command("cmd", "/c", "cls")
		cmd.Stdout = os.Stdout
		err := cmd.Run()
		if err != nil {
			color.Red("清屏命令执行失败")
		}
	} else {
		cmd := exec.Command("clear")
		cmd.Stdout = os.Stdout
		err := cmd.Run()
		if err != nil {
			color.Red("清屏命令执行失败")
		}
	}
}
