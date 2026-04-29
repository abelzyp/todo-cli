package main

import (
	"fmt"
	"os"

	"github.com/local/todo-cli/cmd"
	"github.com/spf13/cobra"
)

func main() {
	root := &cobra.Command{
		Use:   "todo",
		Short: "Track TODO comments in your codebase",
	}
	root.SilenceErrors = true
	root.SilenceUsage = true
	root.AddCommand(cmd.NewScanCmd())
	root.AddCommand(cmd.NewTrendCmd())
	root.AddCommand(cmd.NewInstallHooksCmd())
	root.AddCommand(cmd.NewUninstallHooksCmd())
	root.AddCommand(cmd.NewSnapshotCmd())
	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
