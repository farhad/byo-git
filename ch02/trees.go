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

// Snapshot stores every file under dir as a blob and every directory as a tree, and returns the root tree's name.
func Snapshot(gitDir, dir string) (string, error) {
	infos, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	var entries []Entry
	for _, info := range infos {
		if info.Name() == ".git" {
			continue
		}
		path := filepath.Join(dir, info.Name())
		switch {
		case info.IsDir():
			id, err := Snapshot(gitDir, path)
			if err != nil {
				return "", err
			}
			entries = append(entries, Entry{"40000", info.Name(), id})
		case info.Type().IsRegular():
			data, err := os.ReadFile(path)
			if err != nil {
				return "", err
			}
			id, err := objects.Write(gitDir, "blob", data)
			if err != nil {
				return "", err
			}
			mode := "100644"
			if st, err := info.Info(); err == nil && st.Mode()&0o111 != 0 {
				mode = "100755"
			}
			entries = append(entries, Entry{mode, info.Name(), id})
		}
	}
	return WriteTree(gitDir, entries)
}
