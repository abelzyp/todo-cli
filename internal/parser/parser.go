package parser

import (
	"path/filepath"
	"strings"
)

type TodoItem struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Type    string `json:"type"`
	Content string `json:"content"`
	Author  string `json:"author"`
	AgeDays int    `json:"age_days"`
}

type Parser interface {
	Parse(filename string, lines []string) []TodoItem
}

var todoTypes = []string{"TODO", "FIXME", "HACK", "XXX"}

func IsTodoType(s string) bool {
	for _, t := range todoTypes {
		if s == t {
			return true
		}
	}
	return false
}

var registry = map[string]Parser{
	".go":   NewLineCommentParser("//"),
	".js":   NewLineCommentParser("//"),
	".ts":   NewLineCommentParser("//"),
	".jsx":  NewLineCommentParser("//"),
	".tsx":  NewLineCommentParser("//"),
	".java": NewLineCommentParser("//"),
	".c":    NewLineCommentParser("//"),
	".cpp":  NewLineCommentParser("//"),
	".rs":   NewLineCommentParser("//"),
	".py":   NewLineCommentParser("#"),
	".rb":   NewLineCommentParser("#"),
	".sh":   NewLineCommentParser("#"),
	".yaml": NewLineCommentParser("#"),
	".yml":  NewLineCommentParser("#"),
	".sql":  NewLineCommentParser("--"),
}

func ForFile(filename string) Parser {
	ext := strings.ToLower(filepath.Ext(filename))
	return registry[ext]
}
