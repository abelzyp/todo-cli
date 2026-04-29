package parser_test

import (
	"testing"
	"github.com/local/todo-cli/internal/parser"
)

func TestLineCommentParser_Go(t *testing.T) {
	p := parser.NewLineCommentParser("//")
	items := p.Parse("main.go", []string{
		"package main",
		"// TODO: fix this",
		"// FIXME(alice): broken",
		"// just a comment",
		"func foo() {}",
	})
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[0].Type != "TODO" || items[0].Line != 2 {
		t.Errorf("unexpected item[0]: %+v", items[0])
	}
	if items[1].Type != "FIXME" || items[1].Line != 3 {
		t.Errorf("unexpected item[1]: %+v", items[1])
	}
}

func TestLineCommentParser_Python(t *testing.T) {
	p := parser.NewLineCommentParser("#")
	items := p.Parse("script.py", []string{
		"# TODO: add tests",
		"x = 1",
	})
	if len(items) != 1 || items[0].Type != "TODO" {
		t.Fatalf("unexpected: %+v", items)
	}
}
