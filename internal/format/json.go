package format

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/local/todo-cli/internal/parser"
)

type JSONFormatter struct {
	w io.Writer
}

func NewJSONFormatter(w io.Writer) *JSONFormatter {
	return &JSONFormatter{w: w}
}

func (f *JSONFormatter) Render(items []parser.TodoItem) {
	enc := json.NewEncoder(f.w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(items); err != nil {
		fmt.Fprintf(os.Stderr, "todo: JSON encode error: %v\n", err)
	}
}
