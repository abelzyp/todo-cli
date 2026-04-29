package blame

import (
	"fmt"
	"time"

	gogit "github.com/go-git/go-git/v5"
)

// Annotate 返回文件每一行（1-indexed）对应的 AgeDays。
// 如果 repoRoot 不是 git 仓库，或文件不在 git 中，返回空 map 和 nil error。
func Annotate(repoRoot, relPath string) (map[int]int, error) {
	repo, err := gogit.PlainOpen(repoRoot)
	if err != nil {
		return map[int]int{}, nil
	}
	head, err := repo.Head()
	if err != nil {
		return map[int]int{}, nil
	}
	commit, err := repo.CommitObject(head.Hash())
	if err != nil {
		return nil, fmt.Errorf("blame: get commit: %w", err)
	}
	result, err := gogit.Blame(commit, relPath)
	if err != nil {
		return map[int]int{}, nil
	}
	now := time.Now()
	ages := make(map[int]int, len(result.Lines))
	for i, line := range result.Lines {
		days := int(now.Sub(line.Date).Hours() / 24)
		ages[i+1] = days
	}
	return ages, nil
}
