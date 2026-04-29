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
		typ, author, content := extractTodoType(rest)
		if typ == "" {
			continue
		}
		items = append(items, TodoItem{
			File:    filename,
			Line:    i + 1,
			Type:    typ,
			Author:  author,
			Content: content,
		})
	}
	return items
}

func extractTodoType(s string) (typ, author, content string) {
	end := strings.IndexFunc(s, func(r rune) bool {
		return !unicode.IsUpper(r)
	})
	var word string
	if end == -1 {
		word = s
	} else {
		word = s[:end]
	}
	if word == "" {
		return "", "", ""
	}
	if !IsTodoType(word) {
		return "", "", ""
	}
	rest := strings.TrimSpace(s[len(word):])
	if strings.HasPrefix(rest, "(") {
		closeIdx := strings.Index(rest, ")")
		if closeIdx != -1 {
			author = rest[1:closeIdx]
			rest = strings.TrimSpace(rest[closeIdx+1:])
		}
	}
	rest = strings.TrimPrefix(rest, ":")
	return word, author, strings.TrimSpace(rest)
}
