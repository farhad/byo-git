package objects

import (
	"os"
	"path/filepath"
	"testing"

	"byogit/internal/gitcheck"
)

// Chapter 1 check: git cat-file reads what Write stored.
func TestRealGitReadsBlob(t *testing.T) {
	dir := t.TempDir()
	gitDir := filepath.Join(dir, ".git")
	if err := Init(gitDir); err != nil {
		t.Fatal(err)
	}
	cases := []struct{ content, id string }{
		{"hello\n", "ce013625030ba8dba906f756967f9e9ca394464a"},
		{"", "e69de29bb2d1d6434b8b29ae775ad8c2e48c5391"},
		{"binary \x00 bytes \xff\n", ""},
	}
	for _, c := range cases {
		id, err := Write(gitDir, "blob", []byte(c.content))
		if err != nil {
			t.Fatal(err)
		}
		if c.id != "" && id != c.id {
			t.Errorf("Write(%q) = %s, want %s", c.content, id, c.id)
		}
		if got := gitcheck.Git(t, dir, "cat-file", "-p", id); got != c.content {
			t.Errorf("git cat-file -p %s = %q, want %q", id, got, c.content)
		}
		if got := gitcheck.Git(t, dir, "cat-file", "-t", id); got != "blob\n" {
			t.Errorf("git cat-file -t = %q, want blob", got)
		}
		kind, data, err := Read(gitDir, id)
		if err != nil || kind != "blob" || string(data) != c.content {
			t.Errorf("Read round trip = %q %q %v", kind, data, err)
		}
	}
	gitcheck.Git(t, dir, "fsck", "--strict")
}

// Writing identical content again must leave the stored file alone: the early return skips the rewrite.
func TestWriteTwiceLeavesFileUntouched(t *testing.T) {
	gitDir := filepath.Join(t.TempDir(), ".git")
	Init(gitDir)
	id, _ := Write(gitDir, "blob", []byte("same"))
	path := filepath.Join(gitDir, "objects", id[:2], id[2:])
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	again, err := Write(gitDir, "blob", []byte("same"))
	if err != nil || again != id {
		t.Fatalf("second write: %s %v", again, err)
	}
	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !os.SameFile(before, after) {
		t.Error("second Write replaced the object file instead of returning early")
	}
}
