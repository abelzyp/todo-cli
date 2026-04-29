package format_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/fatih/color"
	"github.com/local/todo-cli/internal/format"
	"github.com/local/todo-cli/internal/parser"
	"github.com/local/todo-cli/internal/snapshot"
)

func TestJSONFormatter(t *testing.T) {
	items := []parser.TodoItem{
		{File: "main.go", Line: 2, Type: "TODO", Content: "fix this", AgeDays: 5},
	}
	var buf bytes.Buffer
	f := format.NewJSONFormatter(&buf)
	f.Render(items)
	out := buf.String()
	if !strings.Contains(out, `"Type": "TODO"`) && !strings.Contains(out, `"type": "TODO"`) &&
		!strings.Contains(out, `"Type":"TODO"`) && !strings.Contains(out, `"type":"TODO"`) {
		t.Errorf("expected JSON with TODO type, got: %s", out)
	}
	if !strings.Contains(out, "fix this") {
		t.Errorf("expected JSON with content, got: %s", out)
	}
}

func TestTerminalFormatter_Output(t *testing.T) {
	color.NoColor = true
	items := []parser.TodoItem{
		{File: "main.go", Line: 2, Type: "TODO", Content: "fix this", AgeDays: 5},
		{File: "main.go", Line: 4, Type: "FIXME", Content: "broken", AgeDays: 0},
	}
	var buf bytes.Buffer
	f := format.NewTerminalFormatter(&buf)
	f.Render(items)
	out := buf.String()
	if !strings.Contains(out, "main.go") {
		t.Errorf("expected filename in output, got: %s", out)
	}
	if !strings.Contains(out, "2 item(s) found") {
		t.Errorf("expected item count in output, got: %s", out)
	}
	if !strings.Contains(out, "[5d]") {
		t.Errorf("expected age [5d] in output, got: %s", out)
	}
}

func TestTerminalFormatter_Empty(t *testing.T) {
	color.NoColor = true
	var buf bytes.Buffer
	f := format.NewTerminalFormatter(&buf)
	f.Render(nil)
	out := buf.String()
	if !strings.Contains(out, "0 item(s) found") {
		t.Errorf("expected 0 items message, got: %s", out)
	}
}

func TestTrendFormatter_Empty(t *testing.T) {
	var buf bytes.Buffer
	f := format.NewTrendFormatter(&buf, 10)
	f.RenderSnapshots(nil)
	if !strings.Contains(buf.String(), "no snapshot") {
		t.Errorf("expected 'no snapshot' message, got: %s", buf.String())
	}
}

func TestTrendFormatter_WithData(t *testing.T) {
	snaps := []snapshot.Snapshot{
		{Commit: "abc", Timestamp: time.Now().Add(-2 * 24 * time.Hour), Total: 10},
		{Commit: "def", Timestamp: time.Now().Add(-1 * 24 * time.Hour), Total: 12},
		{Commit: "ghi", Timestamp: time.Now(), Total: 11},
	}
	var buf bytes.Buffer
	f := format.NewTrendFormatter(&buf, 10)
	f.RenderSnapshots(snaps)
	out := buf.String()
	// 应包含 commit 标识符
	if !strings.Contains(out, "abc") {
		t.Errorf("unexpected trend output (missing abc): %s", out)
	}
	// 应包含最大值 12
	if !strings.Contains(out, "12") {
		t.Errorf("unexpected trend output (missing 12): %s", out)
	}
}
