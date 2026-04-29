package parser

import (
	"strings"
	"unicode"
)

type LineCommentParser struct {
	prefix string
}

func NewLineCommentParser(prefix string) *LineCommentParser {
	return &LineCommentParser{prefix: prefix}
}

func (p *LineCommentParser) Parse(filename string, lines []string) []TodoItem {
	var items []TodoItem
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, p.prefix) {
			continue
		}
		rest := strings.TrimSpace(trimmed[len(p.prefix):])
		typ, content := extractTodoType(rest)
		if typ == "" {
			continue
		}
		items = append(items, TodoItem{
			File:    filename,
			Line:    i + 1,
			Type:    typ,
			Content: content,
		})
	}
	return items
}

func extractTodoType(s string) (typ, content string) {
	end := strings.IndexFunc(s, func(r rune) bool {
		return !unicode.IsUpper(r)
	})
	var word string
	if end == -1 {
		word = s
	} else {
		word = s[:end]
	}
	if !IsTodoType(word) {
		return "", ""
	}
	rest := strings.TrimSpace(s[len(word):])
	if strings.HasPrefix(rest, "(") {
		close := strings.Index(rest, ")")
		if close != -1 {
			rest = strings.TrimSpace(rest[close+1:])
		}
	}
	rest = strings.TrimPrefix(rest, ":")
	return word, strings.TrimSpace(rest)
}
