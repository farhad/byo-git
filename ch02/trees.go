// Package trees is chapter 2: directory snapshots.
package trees

import (
	"bytes"
	"encoding/hex"
	"os"
	"path/filepath"
	"sort"

	objects "byogit/ch01"
)

// Entry is one line of a tree: a mode, a name and the object it points at.
type Entry struct {
	Mode string // "100644" file, "100755" executable, "40000" directory
	Name string
	ID   string // hex object name
}

// sortKey is git's ordering: byte order, with a directory compared as if its name ended in "/".
func (e Entry) sortKey() string {
	if e.Mode == "40000" {
		return e.Name + "/"
	}
	return e.Name
}

// Encode serialises entries as "<mode> <name>\x00<20 raw id bytes>" repeated.
func Encode(entries []Entry) ([]byte, error) {
	sorted := append([]Entry(nil), entries...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].sortKey() < sorted[j].sortKey() })
	var buf bytes.Buffer
	for _, e := range sorted {
		raw, err := hex.DecodeString(e.ID)
		if err != nil {
			return nil, err
		}
		buf.WriteString(e.Mode + " " + e.Name + "\x00")
		buf.Write(raw)
	}
	return buf.Bytes(), nil
}

// WriteTree stores one tree object and returns its name.
func WriteTree(gitDir string, entries []Entry) (string, error) {
	data, err := Encode(entries)
	if err != nil {
		return "", err
	}
	return objects.Write(gitDir, "tree", data)
}

// Snapshot stores every regular file under dir as a blob and every directory as a tree, and returns the root tree's name. As git does, it records only the owner's execute bit and leaves out empty folders; unlike git add -A it skips symlinks and ignores .gitignore.
func Snapshot(gitDir, dir string) (string, error) {
	id, _, err := snapshot(gitDir, dir)
	return id, err
}

// snapshot also returns how many entries the tree holds, so the caller can leave out empty folders as git does.
func snapshot(gitDir, dir string) (string, int, error) {
	infos, err := os.ReadDir(dir)
	if err != nil {
		return "", 0, err
	}
	var entries []Entry
	for _, info := range infos {
		if info.Name() == ".git" {
			continue
		}
		path := filepath.Join(dir, info.Name())
		switch {
		case info.IsDir():
			id, n, err := snapshot(gitDir, path)
			if err != nil {
				return "", 0, err
			}
			if n > 0 {
				entries = append(entries, Entry{"40000", info.Name(), id})
			}
		case info.Type().IsRegular():
			data, err := os.ReadFile(path)
			if err != nil {
				return "", 0, err
			}
			id, err := objects.Write(gitDir, "blob", data)
			if err != nil {
				return "", 0, err
			}
			mode := "100644"
			if st, err := info.Info(); err == nil && st.Mode()&0o100 != 0 {
				mode = "100755"
			}
			entries = append(entries, Entry{mode, info.Name(), id})
		}
	}
	id, err := WriteTree(gitDir, entries)
	return id, len(entries), err
}
