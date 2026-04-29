package cmd

import (
	"os"

	"github.com/local/todo-cli/internal/format"
	"github.com/local/todo-cli/internal/scanner"
	"github.com/spf13/cobra"
)

func NewScanCmd() *cobra.Command {
	var filterType string
	var minAge int
	var outputFormat string

	cmd := &cobra.Command{
		Use:   "scan [dir]",
		Short: "Scan for TODO comments",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root := "."
			if len(args) == 1 {
				root = args[0]
			}
			items, err := scanner.Scan(root, scanner.Options{
				Type:       filterType,
				MinAgeDays: minAge,
			})
			if err != nil {
				return err
			}
			switch outputFormat {
			case "json":
				format.NewJSONFormatter(os.Stdout).Render(items)
			default:
				format.NewTerminalFormatter(os.Stdout).Render(items)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&filterType, "type", "", "filter by type (TODO, FIXME, HACK, XXX)")
	cmd.Flags().IntVar(&minAge, "age", 0, "only show items older than N days")
	cmd.Flags().StringVar(&outputFormat, "format", "terminal", "output format: terminal, json")
	return cmd
}
