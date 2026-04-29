package cmd

import (
	"fmt"
	"os"
	"strings"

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
			if filterType != "" {
				switch strings.ToUpper(filterType) {
				case "TODO", "FIXME", "HACK", "XXX":
					// valid
				default:
					return fmt.Errorf("invalid type %q: must be one of TODO, FIXME, HACK, XXX", filterType)
				}
				filterType = strings.ToUpper(filterType)
			}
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
			case "terminal", "":
				format.NewTerminalFormatter(os.Stdout).Render(items)
			default:
				return fmt.Errorf("unknown format %q: must be terminal or json", outputFormat)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&filterType, "type", "", "filter by type (TODO, FIXME, HACK, XXX)")
	cmd.Flags().IntVar(&minAge, "age", 0, "only show items with age >= N days")
	cmd.Flags().StringVar(&outputFormat, "format", "terminal", "output format: terminal, json")
	return cmd
}
