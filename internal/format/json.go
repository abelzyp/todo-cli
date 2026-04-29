package format

import (
	"encoding/json"
	"io"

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
	enc.Encode(items)
}
