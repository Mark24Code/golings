package cmd

import (
	"os"

	"github.com/fatih/color"
	"github.com/madhank93/golings/golings/exercises"
	"github.com/madhank93/golings/golings/ui"
	"github.com/spf13/cobra"
)

func ListCmd(infoFile string) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "列出所有练习",
		Run: func(cmd *cobra.Command, args []string) {
			exs, err := exercises.List(infoFile)
			if err != nil {
				color.Red(err.Error())
				os.Exit(1)
			}
			ui.PrintList(os.Stdout, exs)
		},
	}
}
