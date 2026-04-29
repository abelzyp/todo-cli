package format

import (
	"fmt"
	"io"
	"sort"

	"github.com/fatih/color"
	"github.com/local/todo-cli/internal/parser"
)

var typeColors = map[string]func(...interface{}) string{
	"TODO":  color.New(color.FgCyan).SprintFunc(),
	"FIXME": color.New(color.FgRed, color.Bold).SprintFunc(),
	"HACK":  color.New(color.FgYellow).SprintFunc(),
	"XXX":   color.New(color.FgMagenta).SprintFunc(),
}

type TerminalFormatter struct {
	w io.Writer
}

func NewTerminalFormatter(w io.Writer) *TerminalFormatter {
	return &TerminalFormatter{w: w}
}

func (f *TerminalFormatter) Render(items []parser.TodoItem) {
	groups := map[string][]parser.TodoItem{}
	var files []string
	for _, item := range items {
		if _, ok := groups[item.File]; !ok {
			files = append(files, item.File)
		}
		groups[item.File] = append(groups[item.File], item)
	}
	sort.Strings(files)

	for _, file := range files {
		fmt.Fprintf(f.w, "\n%s\n", color.New(color.Bold).Sprint(file))
		for _, item := range groups[file] {
			colorFn, ok := typeColors[item.Type]
			if !ok {
				colorFn = fmt.Sprint
			}
			age := ""
			if item.AgeDays > 0 {
				age = fmt.Sprintf(" [%dd]", item.AgeDays)
			}
			fmt.Fprintf(f.w, "  %d\t%s%s  %s\n",
				item.Line,
				colorFn(item.Type),
				age,
				item.Content,
			)
		}
	}
	fmt.Fprintf(f.w, "\n%d item(s) found\n", len(items))
}
