package lmms

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteAtomicCreatesParent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "dir", "output.mmp")
	data := []byte("<lmms-project/>")
	if err := WriteAtomic(path, data); err != nil {
		t.Fatalf("WriteAtomic() error = %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(got) != string(data) {
		t.Fatalf("file = %q, want %q", got, data)
	}
	assertNoTempFiles(t, filepath.Dir(path), "output.mmp")
}

func TestNoPartialFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "output.mmp")
	if err := WriteAtomic(path, []byte("old")); err != nil {
		t.Fatalf("WriteAtomic(old) error = %v", err)
	}
	if err := WriteAtomic(path, []byte("new")); err != nil {
		t.Fatalf("WriteAtomic(new) error = %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(got) != "new" {
		t.Fatalf("file = %q, want new", got)
	}
	assertNoTempFiles(t, dir, "output.mmp")

	targetDir := filepath.Join(dir, "target.mmp")
	if err := os.Mkdir(targetDir, 0o755); err != nil {
		t.Fatalf("Mkdir() error = %v", err)
	}
	if err := WriteAtomic(targetDir, []byte("data")); err == nil {
		t.Fatal("WriteAtomic(directory) error = nil, want error")
	}
	assertNoTempFiles(t, dir, "target.mmp")
}

func assertNoTempFiles(t *testing.T, dir, base string) {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(dir, base+".tmp-*"))
	if err != nil {
		t.Fatalf("Glob() error = %v", err)
	}
	if len(matches) != 0 {
		t.Fatalf("leftover temporary files = %v", matches)
	}
}
