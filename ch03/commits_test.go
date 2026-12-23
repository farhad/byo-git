package commits

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	objects "byogit/ch01"
	trees "byogit/ch02"
	"byogit/internal/gitcheck"
)

var ada = Signature{"Ada Lovelace", "ada@example.com", 1700000000, "+0000"}

// Chapter 3 check: git log walks the two commits we wrote, newest first, and fsck accepts them.
func TestRealGitLogsHistory(t *testing.T) {
	work := t.TempDir()
	gitDir := filepath.Join(work, ".git")
	if err := objects.Init(gitDir); err != nil {
		t.Fatal(err)
	}

	os.WriteFile(filepath.Join(work, "a.txt"), []byte("one\n"), 0o644)
	tree1, _ := trees.Snapshot(gitDir, work)
	first, err := Create(gitDir, tree1, "first commit", ada)
	if err != nil {
		t.Fatal(err)
	}

	os.WriteFile(filepath.Join(work, "a.txt"), []byte("two\n"), 0o644)
	tree2, _ := trees.Snapshot(gitDir, work)
	second, err := Create(gitDir, tree2, "second commit", ada)
	if err != nil {
		t.Fatal(err)
	}

	got := gitcheck.Git(t, work, "log", "--format=%H %P|%an|%s")
	want := second + " " + first + "|Ada Lovelace|second commit\n" + first + " |Ada Lovelace|first commit\n"
	if got != want {
		t.Errorf("git log =\n%q\nwant\n%q", got, want)
	}
	if out := gitcheck.Git(t, work, "show", "HEAD:a.txt"); out != "two\n" {
		t.Errorf("git show HEAD:a.txt = %q", out)
	}
	gitcheck.Git(t, work, "fsck", "--strict")
}

// Real git, given the same tree, parent, signature and message, must produce the same commit name.
func TestCommitNameMatchesGit(t *testing.T) {
	work := t.TempDir()
	gitDir := filepath.Join(work, ".git")
	objects.Init(gitDir)
	os.WriteFile(filepath.Join(work, "f"), []byte("x\n"), 0o644)
	tree, _ := trees.Snapshot(gitDir, work)

	id, err := Write(gitDir, Commit{Tree: tree, Author: ada, Committer: ada, Message: "root"})
	if err != nil {
		t.Fatal(err)
	}
	real := strings.TrimSpace(gitcheck.Git(t, work, "commit-tree", tree, "-m", "root"))
	if id != real {
		t.Errorf("our commit = %s, git commit-tree = %s", id, real)
	}
}

// Create on a detached HEAD moves HEAD itself and writes no stray file named after the commit.
func TestCreateOnDetachedHead(t *testing.T) {
	work := t.TempDir()
	gitDir := filepath.Join(work, ".git")
	objects.Init(gitDir)
	os.WriteFile(filepath.Join(work, "a.txt"), []byte("one\n"), 0o644)
	tree, _ := trees.Snapshot(gitDir, work)
	first, _ := Create(gitDir, tree, "first", ada)
	if err := os.WriteFile(filepath.Join(gitDir, "HEAD"), []byte(first+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	second, err := Create(gitDir, tree, "second", ada)
	if err != nil {
		t.Fatal(err)
	}
	head, _ := os.ReadFile(filepath.Join(gitDir, "HEAD"))
	if strings.TrimSpace(string(head)) != second {
		t.Errorf("HEAD = %q, want %s", head, second)
	}
	if _, err := os.Stat(filepath.Join(gitDir, second)); err == nil {
		t.Errorf("stray file .git/%s", second)
	}
	if got := gitcheck.Git(t, work, "log", "--format=%s"); got != "second\nfirst\n" {
		t.Errorf("git log = %q", got)
	}
}
