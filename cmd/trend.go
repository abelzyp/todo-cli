package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/local/todo-cli/internal/format"
	"github.com/local/todo-cli/internal/snapshot"
	"github.com/spf13/cobra"
)

func NewTrendCmd() *cobra.Command {
	var last int
	var reset bool

	cmd := &cobra.Command{
		Use:   "trend",
		Short: "Show TODO count trend over recent commits",
		RunE: func(cmd *cobra.Command, args []string) error {
			snapPath := filepath.Join(".", ".todo-snapshot.json")
			if reset {
				if err := os.Remove(snapPath); err != nil && !os.IsNotExist(err) {
					return err
				}
				fmt.Println("snapshot reset")
				return nil
			}
			snaps, err := snapshot.Load(snapPath)
			if err != nil {
				return err
			}
			format.NewTrendFormatter(os.Stdout, last).RenderSnapshots(snaps)
			return nil
		},
	}
	cmd.Flags().IntVar(&last, "last", 30, "number of recent commits to show")
	cmd.Flags().BoolVar(&reset, "reset", false, "clear snapshot history")
	return cmd
}
