// Package objects is chapter 1: the content-addressed object store.
package objects

import (
	"bytes"
	"compress/zlib"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
)

// Init creates the smallest directory real git accepts as a repository.
func Init(gitDir string) error {
	for _, d := range []string{"objects", "refs/heads"} {
		if err := os.MkdirAll(filepath.Join(gitDir, d), 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(filepath.Join(gitDir, "HEAD"), []byte("ref: refs/heads/main\n"), 0o644)
}

// Encode returns the bytes git hashes: "<kind> <length>\x00<data>".
func Encode(kind string, data []byte) []byte {
	header := kind + " " + strconv.Itoa(len(data)) + "\x00"
	return append([]byte(header), data...)
}

// Hash returns the object's name: the hex SHA-1 of its encoded form.
func Hash(kind string, data []byte) string {
	sum := sha1.Sum(Encode(kind, data))
	return hex.EncodeToString(sum[:])
}

// Write stores an object and returns its name. Identical content gives the same name, so rewriting is a no-op.
func Write(gitDir, kind string, data []byte) (string, error) {
	id := Hash(kind, data)
	path := filepath.Join(gitDir, "objects", id[:2], id[2:])
	if _, err := os.Stat(path); err == nil {
		return id, nil
	}
	var buf bytes.Buffer
	zw := zlib.NewWriter(&buf)
	zw.Write(Encode(kind, data))
	if err := zw.Close(); err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	// Write to a temporary name first so a crash never leaves a half-written object under its real name.
	tmp, err := os.CreateTemp(filepath.Dir(path), "tmp_obj_")
	if err != nil {
		return "", err
	}
	if _, err := tmp.Write(buf.Bytes()); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	if err := os.Chmod(tmp.Name(), 0o444); err != nil {
		return "", err
	}
	return id, os.Rename(tmp.Name(), path)
}

// Read loads an object and checks its header against its content.
func Read(gitDir, id string) (kind string, data []byte, err error) {
	f, err := os.Open(filepath.Join(gitDir, "objects", id[:2], id[2:]))
	if err != nil {
		return "", nil, err
	}
	defer f.Close()
	zr, err := zlib.NewReader(f)
	if err != nil {
		return "", nil, err
	}
	raw, err := io.ReadAll(zr)
	if err != nil {
		return "", nil, err
	}
	nul := bytes.IndexByte(raw, 0)
	if nul < 0 {
		return "", nil, fmt.Errorf("object %s has no header", id)
	}
	var size int
	if _, err := fmt.Sscanf(string(raw[:nul]), "%s %d", &kind, &size); err != nil {
		return "", nil, err
	}
	data = raw[nul+1:]
	if size != len(data) {
		return "", nil, fmt.Errorf("object %s header says %d bytes, found %d", id, size, len(data))
	}
	return kind, data, nil
}
