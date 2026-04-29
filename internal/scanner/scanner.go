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
	filterType := strings.ToUpper(opts.Type) // S-1: 预计算，避免循环内重复调用

	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			if path == root {
				return err // I-1: root 不可读则向上传播
			}
			return nil // 子目录/文件跳过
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
		rel, err := filepath.Rel(root, path) // I-3: 处理 Rel 错误
		if err != nil {
			return nil // 跳过无法计算相对路径的文件
		}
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
			if filterType != "" && item.Type != filterType {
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
