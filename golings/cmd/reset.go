package cmd

import (
	"github.com/fatih/color"
	"github.com/madhank93/golings/golings/exercises"
	"github.com/spf13/cobra"
)

func ResetCmd(infoFile string) *cobra.Command {
	return &cobra.Command{
		Use:           "reset <exercise name>",
		Short:         "通过 git 把练习恢复到最初的（故意损坏的）状态",
		Args:          cobra.ExactArgs(1),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			exercise, err := exercises.Find(args[0], infoFile)
			if err != nil {
				color.Red("未找到练习 '%s'", args[0])
				return err
			}
			if err := exercises.Reset(exercise); err != nil {
				color.Red(err.Error())
				return err
			}
			color.Green("已将 %s 重置为初始状态", exercise.Name)
			return nil
		},
	}
}
