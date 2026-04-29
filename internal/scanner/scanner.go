package scanner

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"

	"github.com/local/todo-cli/internal/blame"
	"github.com/local/todo-cli/internal/parser"
)

// Options 控制扫描行为。
type Options struct {
	Type       string // 只返回指定类型，空表示全部
	MinAgeDays int    // 只返回存活天数 >= 此值的条目，0 表示全部
}

// Scan 遍历 root 下所有支持的文件，返回 TodoItem 列表。
func Scan(root string, opts Options) ([]parser.TodoItem, error) {
	var results []parser.TodoItem

	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil // 跳过无法访问的条目
		}
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == "vendor" || d.Name() == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		p := parser.ForFile(path)
		if p == nil {
			return nil
		}
		lines, err := readLines(path)
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		items := p.Parse(rel, lines)

		// 注入 blame 信息
		ages, _ := blame.Annotate(root, rel)
		for i := range items {
			if age, ok := ages[items[i].Line]; ok {
				items[i].AgeDays = age
			}
		}

		// 应用过滤器
		for _, item := range items {
			if opts.Type != "" && item.Type != strings.ToUpper(opts.Type) {
				continue
			}
			if opts.MinAgeDays > 0 && item.AgeDays < opts.MinAgeDays {
				continue
			}
			results = append(results, item)
		}
		return nil
	})
	return results, err
}

func readLines(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var lines []string
	s := bufio.NewScanner(f)
	for s.Scan() {
		lines = append(lines, s.Text())
	}
	return lines, s.Err()
}
