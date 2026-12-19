package cmd

import (
	"errors"
	"fmt"
	"time"

	"github.com/fatih/color"
	"github.com/madhank93/golings/golings/exercises"
	"github.com/schollz/progressbar/v3"
	"github.com/spf13/cobra"
)

func RunCmd(infoFile string) *cobra.Command {
	return &cobra.Command{
		Use:   "run next | <exercise name>",
		Short: "运行单个练习",
		Long: `示例：运行下一个待完成练习：golings run next
示例：运行指定练习：golings run variables1`,
		Args:          cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			var exercise exercises.Exercise
			var err error
			if args[0] == "next" {
				exercise, err = exercises.NextPending(infoFile)
			} else {
				exercise, err = exercises.Find(args[0], infoFile)
			}

			spinner := RunSpinner(exercise.Name)

			if errors.Is(err, exercises.ErrExerciseNotFound) {
				color.White("未找到练习 '%s'", args[0])
				return err
			}

			result, err := exercise.Run()

			spinner.Close()

			if err != nil {
				color.Cyan("练习 %s 编译失败\n\n", result.Exercise.Path)
				color.White("请查看下面的输出：\n\n")
				color.Red(result.Err)
				color.Red(result.Out)
				color.Yellow("如果卡住了，可以运行 `golings hint %s` 获取提示", result.Exercise.Name)
			} else {
				color.Green("✅ 测试通过 %s！\n\n", result.Exercise.Path)
				color.Green("恭喜！\n\n")
				color.Green("以下是你的程序输出：\n\n")
				color.Cyan(result.Out)
				if result.Exercise.State() == exercises.Pending {
					color.White("请从文件中移除 'I AM NOT DONE' 以继续\n")
					return fmt.Errorf("练习仍处于待完成状态")
				}
			}

			return err
		},
	}
}

func RunSpinner(exercise string) *progressbar.ProgressBar {
	spinner := progressbar.NewOptions(
		-1, // 负数会让进度条变成旋转指示器（spinner）
		progressbar.OptionEnableColorCodes(true),
		progressbar.OptionSetDescription(color.WhiteString("正在运行练习：%s", exercise)),
		progressbar.OptionOnCompletion(func() {
			color.White("\n运行完成！\n\n")
		}),
	)
	go func() {
		for x := 0; x < 100; x++ {
			spinner.Add(1) // nolint
			time.Sleep(250 * time.Millisecond)
		}
	}()

	return spinner
}
