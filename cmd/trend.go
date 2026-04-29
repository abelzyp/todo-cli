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
		Use:   "trend [dir]",
		Short: "Show TODO count trend over recent commits",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if last < 0 {
				return fmt.Errorf("--last must be >= 0 (use 0 for unlimited)")
			}
			dir := "."
			if len(args) == 1 {
				dir = args[0]
			}
			snapPath := filepath.Join(dir, ".todo-snapshot.json")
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
	cmd.Flags().IntVar(&last, "last", 30, "number of recent commits to show (0 = unlimited)")
	cmd.Flags().BoolVar(&reset, "reset", false, "clear snapshot history")
	return cmd
}
