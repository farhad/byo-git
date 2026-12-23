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
