package cmd

import (
	"fmt"
	"os"

	"github.com/fatih/color"
	"github.com/madhank93/golings/golings/exercises"
	"github.com/schollz/progressbar/v3"
	"github.com/spf13/cobra"
)

func VerifyCmd(infoFile string) *cobra.Command {
	return &cobra.Command{
		Use:   "verify",
		Short: "验证所有练习",
		Run: func(cmd *cobra.Command, args []string) {
			allExercises, err := exercises.List(infoFile)
			if err != nil {
				color.Red(err.Error())
				os.Exit(1)
			}

			bar := progressbar.NewOptions(
				len(allExercises),
				progressbar.OptionSetWidth(50),
				progressbar.OptionEnableColorCodes(true),
				progressbar.OptionSetPredictTime(false),
				progressbar.OptionSetElapsedTime(false),
				progressbar.OptionSetDescription("[cyan][reset] 正在运行练习"),
				progressbar.OptionSetTheme(progressbar.Theme{
					Saucer:        "[yellow]=[reset]",
					SaucerHead:    "[yellow]>[reset]",
					SaucerPadding: " ",
					BarStart:      "[",
					BarEnd:        "]",
				}),
			)
			if err := bar.RenderBlank(); err != nil {
				color.Red(err.Error())
				os.Exit(1)
			}

			for _, exercise := range allExercises {
				bar.Describe(fmt.Sprintf("正在运行 %s", exercise.Name))
				result, _ := exercise.Run()
				bar.Add(1) // nolint

				if result.Err != "" {
					fmt.Print("\n\n")
					color.Cyan("练习 %s 编译失败\n\n", exercise.Path)
					color.White("请查看下面的输出：\n\n")
					color.Red(result.Err)
					color.Red(result.Out)
					os.Exit(1)
				}
			}

			color.Green("恭喜！！！")
			color.Green("你已通过所有练习")
		},
	}
}
