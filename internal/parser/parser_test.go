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
	if items[1].Author != "alice" {
		t.Errorf("expected Author=alice, got %q", items[1].Author)
	}
	if items[0].Content != "fix this" {
		t.Errorf("unexpected Content: %q", items[0].Content)
	}
	if items[1].Content != "broken" {
		t.Errorf("unexpected Content: %q", items[1].Content)
	}
}

func TestForFile(t *testing.T) {
	if parser.ForFile("main.go") == nil {
		t.Error("expected non-nil parser for main.go")
	}
	if parser.ForFile("script.py") == nil {
		t.Error("expected non-nil parser for script.py")
	}
	if parser.ForFile("image.png") != nil {
		t.Error("expected nil parser for image.png")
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
