package cmd

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/fatih/color"
	"github.com/madhank93/golings/golings/tui"
	"github.com/spf13/cobra"
)

func WatchCmd(infoFile string) *cobra.Command {
	var start string
	cmd := &cobra.Command{
		Use:           "watch",
		Short:         "交互式 TUI：边编辑边验证练习",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			m, err := tui.New(infoFile)
			if err != nil {
				return err
			}
			defer m.Close()
			if start != "" {
				if err := m.MoveTo(start); err != nil {
					color.Red("未找到练习 '%s'", start)
					return err
				}
			}
			p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion())
			_, err = p.Run()
			return err
		},
	}
	cmd.Flags().StringVarP(&start, "exercise", "e", "", "直接打开该练习，而不是第一个待完成的练习")
	return cmd
}
