package blame_test

import (
	"os"
	"testing"
	"time"

	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/local/todo-cli/internal/blame"
)

func makeTestRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	repo, err := gogit.PlainInit(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	w, err := repo.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	path := dir + "/main.go"
	os.WriteFile(path, []byte("// TODO: test\nfunc main() {}\n"), 0644)
	_, err = w.Add("main.go")
	if err != nil {
		t.Fatal(err)
	}
	_, err = w.Commit("init", &gogit.CommitOptions{
		Author: &object.Signature{
			Name:  "Alice",
			Email: "alice@example.com",
			When:  time.Now().Add(-48 * time.Hour),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestAnnotate(t *testing.T) {
	dir := makeTestRepo(t)
	ages, err := blame.Annotate(dir, "main.go")
	if err != nil {
		t.Fatal(err)
	}
	// 行 1 的 age 应该接近 2 天
	if ages[1] < 1 {
		t.Errorf("expected age >= 1 day, got %d", ages[1])
	}
}

func TestAnnotate_UntrackedFile(t *testing.T) {
	dir := makeTestRepo(t)
	// 写一个新文件但不 commit
	os.WriteFile(dir+"/untracked.go", []byte("// TODO: new\n"), 0644)
	ages, err := blame.Annotate(dir, "untracked.go")
	if err != nil {
		t.Fatal(err)
	}
	if len(ages) != 0 {
		t.Fatalf("expected empty map for untracked file, got %v", ages)
	}
}

func TestAnnotate_NonGitDir(t *testing.T) {
	dir := t.TempDir()
	ages, err := blame.Annotate(dir, "main.go")
	if err != nil {
		t.Fatal(err)
	}
	if len(ages) != 0 {
		t.Fatalf("expected empty map for non-git dir, got %v", ages)
	}
}
