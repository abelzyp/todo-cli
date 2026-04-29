package scanner_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/local/todo-cli/internal/scanner"
)

func TestScan_FindsTodos(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "main.go"), []byte(
		"package main\n// TODO: fix this\nfunc main() {}\n// FIXME: broken\n",
	), 0644)
	// 非支持类型应被跳过
	os.WriteFile(filepath.Join(dir, "image.png"), []byte("binary"), 0644)

	items, err := scanner.Scan(dir, scanner.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
}

func TestScan_FilterByType(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "main.go"), []byte(
		"// TODO: a\n// FIXME: b\n// HACK: c\n",
	), 0644)

	items, err := scanner.Scan(dir, scanner.Options{Type: "FIXME"})
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Type != "FIXME" {
		t.Fatalf("unexpected: %+v", items)
	}
}

func TestScan_FilterByAge(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("// TODO: old\n"), 0644)
	// 非 git 目录，AgeDays=0，MinAgeDays=1 应过滤掉所有
	items, err := scanner.Scan(dir, scanner.Options{MinAgeDays: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 0 {
		t.Fatalf("expected 0 items after age filter, got %d", len(items))
	}
}

func TestScan_SkipsVendorAndGitDirs(t *testing.T) {
	dir := t.TempDir()
	// vendor 目录应跳过
	os.MkdirAll(filepath.Join(dir, "vendor"), 0755)
	os.WriteFile(filepath.Join(dir, "vendor", "lib.go"), []byte("// TODO: vendor\n"), 0644)
	// node_modules 目录应跳过（I-2）
	os.MkdirAll(filepath.Join(dir, "node_modules"), 0755)
	os.WriteFile(filepath.Join(dir, "node_modules", "dep.js"), []byte("// TODO: dep\n"), 0644)
	// 正常文件应扫描
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("// TODO: real\n"), 0644)

	items, err := scanner.Scan(dir, scanner.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item (vendor and node_modules skipped), got %d: %+v", len(items), items)
	}
}
