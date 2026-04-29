package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	gogit "github.com/go-git/go-git/v5"
	"github.com/local/todo-cli/internal/scanner"
	"github.com/local/todo-cli/internal/snapshot"
	"github.com/spf13/cobra"
)

const hookMarker = "# todo-cli managed"
const hookBody = `
# todo-cli managed
todo _snapshot 2>/dev/null || true
`

func NewInstallHooksCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "install-hooks",
		Short: "Install git post-commit hook in current repo",
		RunE: func(cmd *cobra.Command, args []string) error {
			hookPath, err := findHookPath()
			if err != nil {
				return err
			}
			existing := ""
			data, err := os.ReadFile(hookPath)
			if err == nil {
				existing = string(data)
			}
			if strings.Contains(existing, hookMarker) {
				fmt.Println("already installed")
				return nil
			}
			var content string
			if existing != "" {
				fmt.Println("existing post-commit detected, appending todo-cli hook")
				content = existing + "\n" + hookBody
			} else {
				content = "#!/bin/sh\n" + hookBody
			}
			if err := os.WriteFile(hookPath, []byte(content), 0755); err != nil {
				return err
			}
			fmt.Printf("hook installed at %s\n", hookPath)
			return nil
		},
	}
}

func NewUninstallHooksCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "uninstall-hooks",
		Short: "Remove todo-cli from git post-commit hook",
		RunE: func(cmd *cobra.Command, args []string) error {
			hookPath, err := findHookPath()
			if err != nil {
				return err
			}
			data, err := os.ReadFile(hookPath)
			if os.IsNotExist(err) {
				fmt.Println("no hook found")
				return nil
			}
			if err != nil {
				return err
			}
			content := string(data)
			if !strings.Contains(content, hookMarker) {
				fmt.Println("todo-cli hook not found in post-commit")
				return nil
			}
			content = strings.ReplaceAll(content, hookBody, "")
			content = strings.TrimRight(content, "\n") + "\n"
			if err := os.WriteFile(hookPath, []byte(content), 0755); err != nil {
				return err
			}
			fmt.Println("hook removed")
			return nil
		},
	}
}

// NewSnapshotCmd は post-commit hook が呼ぶ内部コマンド（ユーザーには非表示）。
func NewSnapshotCmd() *cobra.Command {
	return &cobra.Command{
		Use:    "_snapshot",
		Hidden: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			items, err := scanner.Scan(".", scanner.Options{})
			if err != nil {
				return err
			}
			counts := map[string]int{}
			oldest := 0
			for _, item := range items {
				counts[item.Type]++
				if item.AgeDays > oldest {
					oldest = item.AgeDays
				}
			}
			commitSHA := "unknown"
			repo, err := gogit.PlainOpen(".")
			if err == nil {
				if head, err := repo.Head(); err == nil {
					h := head.Hash().String()
					if len(h) >= 7 {
						commitSHA = h[:7]
					} else {
						commitSHA = h
					}
				}
			}
			prevTotal := loadPrevTotal()
			snap := snapshot.Snapshot{
				Commit:    commitSHA,
				Timestamp: time.Now(),
				Counts:    counts,
				OldestAge: oldest,
				Total:     len(items),
			}
			if err := snapshot.Append(".todo-snapshot.json", snap); err != nil {
				return err
			}
			printBanner(snap, prevTotal)
			return nil
		},
	}
}

func printBanner(snap snapshot.Snapshot, prevTotal int) {
	diff := snap.Total - prevTotal
	diffStr := ""
	if prevTotal >= 0 {
		if diff > 0 {
			diffStr = fmt.Sprintf("+%d new   ", diff)
		} else if diff < 0 {
			diffStr = fmt.Sprintf("%d removed   ", -diff)
		}
	}
	fixme := snap.Counts["FIXME"]
	fmt.Printf("┌─ TODO Snapshot ──────────────────────────────┐\n")
	fmt.Printf("│  %s%d total   FIXME:%d   oldest: %dd              │\n", diffStr, snap.Total, fixme, snap.OldestAge)
	fmt.Printf("└──────────────────────────────────────────────┘\n")
}

func loadPrevTotal() int {
	snaps, err := snapshot.Load(".todo-snapshot.json")
	if err != nil || len(snaps) == 0 {
		return -1
	}
	return snaps[len(snaps)-1].Total
}

func findHookPath() (string, error) {
	repo, err := gogit.PlainOpenWithOptions(".", &gogit.PlainOpenOptions{DetectDotGit: true})
	if err != nil {
		return "", fmt.Errorf("not a git repository: %w", err)
	}
	wt, err := repo.Worktree()
	if err != nil {
		return "", err
	}
	hooksDir := filepath.Join(wt.Filesystem.Root(), ".git", "hooks")
	if err := os.MkdirAll(hooksDir, 0755); err != nil {
		return "", err
	}
	return filepath.Join(hooksDir, "post-commit"), nil
}
