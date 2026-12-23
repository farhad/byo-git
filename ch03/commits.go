// Package commits is chapter 3: history.
package commits

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	objects "byogit/ch01"
)

// Signature is a person and a moment, written as "Name <email> unix-seconds +zone".
type Signature struct {
	Name, Email string
	Unix        int64
	Zone        string // "+0000", "-0700"
}

func (s Signature) String() string {
	return fmt.Sprintf("%s <%s> %d %s", s.Name, s.Email, s.Unix, s.Zone)
}

// Commit points at a tree and at zero or more parents.
type Commit struct {
	Tree      string
	Parents   []string
	Author    Signature
	Committer Signature
	Message   string
}

// Encode serialises a commit: header lines, a blank line, then the message.
func (c Commit) Encode() []byte {
	var b strings.Builder
	b.WriteString("tree " + c.Tree + "\n")
	for _, p := range c.Parents {
		b.WriteString("parent " + p + "\n")
	}
	b.WriteString("author " + c.Author.String() + "\n")
	b.WriteString("committer " + c.Committer.String() + "\n\n")
	b.WriteString(c.Message)
	if !strings.HasSuffix(c.Message, "\n") {
		b.WriteString("\n")
	}
	return []byte(b.String())
}

// Write stores the commit and returns its name.
func Write(gitDir string, c Commit) (string, error) {
	return objects.Write(gitDir, "commit", c.Encode())
}

// UpdateRef points a branch (such as "refs/heads/main") at a commit.
func UpdateRef(gitDir, ref, id string) error {
	path := filepath.Join(gitDir, filepath.FromSlash(ref))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(id+"\n"), 0o644)
}

// Head returns the commit HEAD names through its branch, or "" on an unborn branch.
func Head(gitDir string) (string, error) {
	head, err := os.ReadFile(filepath.Join(gitDir, "HEAD"))
	if err != nil {
		return "", err
	}
	ref, ok := strings.CutPrefix(strings.TrimSpace(string(head)), "ref: ")
	if !ok {
		return strings.TrimSpace(string(head)), nil
	}
	id, err := os.ReadFile(filepath.Join(gitDir, filepath.FromSlash(ref)))
	if os.IsNotExist(err) {
		return "", nil
	}
	return strings.TrimSpace(string(id)), err
}

// Create wraps a tree in a commit whose parent is the current HEAD, then moves the branch HEAD names.
// On a detached HEAD there is no branch, so HEAD itself takes the new commit.
func Create(gitDir, tree, message string, who Signature) (string, error) {
	headPath := filepath.Join(gitDir, "HEAD")
	raw, err := os.ReadFile(headPath)
	if err != nil {
		return "", err
	}
	ref, symbolic := strings.CutPrefix(strings.TrimSpace(string(raw)), "ref: ")
	parent, err := Head(gitDir)
	if err != nil {
		return "", err
	}
	c := Commit{Tree: tree, Author: who, Committer: who, Message: message}
	if parent != "" {
		c.Parents = []string{parent}
	}
	id, err := Write(gitDir, c)
	if err != nil {
		return "", err
	}
	if !symbolic {
		return id, os.WriteFile(headPath, []byte(id+"\n"), 0o644)
	}
	return id, UpdateRef(gitDir, ref, id)
}
