package trees

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	objects "byogit/ch01"
	"byogit/internal/gitcheck"
)

func write(t *testing.T, root, name, content string, mode os.FileMode) {
	t.Helper()
	p := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
	os.Chmod(p, mode)
}

// Chapter 2 check: git ls-tree lists what Snapshot stored, and the root tree has the name git itself computes.
func TestRealGitListsTree(t *testing.T) {
	work := t.TempDir()
	// "foo.txt" sorts before the directory "foo" because git compares the directory as "foo/" and '.' < '/'.
	write(t, work, "README.md", "hi\n", 0o644)
	write(t, work, "run.sh", "#!/bin/sh\n", 0o755)
	write(t, work, "foo.txt", "file\n", 0o644)
	write(t, work, "foo/a.txt", "in dir\n", 0o644)
	write(t, work, "foo/deep/b.txt", "deeper\n", 0o644)
	// Git looks only at the owner's execute bit, and never records an empty folder.
	write(t, work, "group.sh", "x\n", 0o645)
	if err := os.MkdirAll(filepath.Join(work, "empty/inner"), 0o755); err != nil {
		t.Fatal(err)
	}

	gitDir := filepath.Join(work, ".git")
	if err := objects.Init(gitDir); err != nil {
		t.Fatal(err)
	}
	root, err := Snapshot(gitDir, work)
	if err != nil {
		t.Fatal(err)
	}

	got := gitcheck.Git(t, work, "ls-tree", root)
	var shape []string
	for _, line := range strings.Split(strings.TrimSpace(got), "\n") {
		f := strings.Fields(line)
		shape = append(shape, f[0]+" "+f[1]+" "+f[3])
	}
	want := []string{"100644 blob README.md", "100644 blob foo.txt", "040000 tree foo", "100644 blob group.sh", "100755 blob run.sh"}
	if strings.Join(shape, "|") != strings.Join(want, "|") {
		t.Errorf("git ls-tree = %v, want %v", shape, want)
	}
	if got := gitcheck.Git(t, work, "ls-tree", "-r", "--name-only", root); got != "README.md\nfoo.txt\nfoo/a.txt\nfoo/deep/b.txt\ngroup.sh\nrun.sh\n" {
		t.Errorf("git ls-tree -r = %q", got)
	}

	// Same files, indexed and written by real git, must give the same root name.
	gitcheck.Git(t, work, "add", "-A")
	if real := strings.TrimSpace(gitcheck.Git(t, work, "write-tree")); real != root {
		t.Errorf("git write-tree = %s, our root = %s", real, root)
	}
	gitcheck.Git(t, work, "fsck", "--strict")
}

// The entry's id is 20 raw bytes in the file; a hex id would make git report a malformed tree.
func TestTreeStoresRawIDs(t *testing.T) {
	data, err := Encode([]Entry{{"100644", "a", "ce013625030ba8dba906f756967f9e9ca394464a"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(data) != len("100644 a\x00")+20 {
		t.Errorf("encoded length = %d", len(data))
	}
}
