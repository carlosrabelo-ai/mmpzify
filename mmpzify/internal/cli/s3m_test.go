package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func s3mFixturePath() string {
	return filepath.Join("..", "..", "..", "testdata", "s3m", "one_sample.s3m")
}

func TestInspectS3MFixture(t *testing.T) {
	path := s3mFixturePath()
	var stdout, stderr bytes.Buffer
	code := runInspect([]string{path}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("runInspect() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	want := "mmpzify inspect: " + path + "\n" +
		"format: s3m\n" +
		"title: One Sample S3M\n" +
		"magic: SCRM channels: 2\n" +
		"song_length: 1 restart: 0\n" +
		"orders: 0\n" +
		"patterns: 1\n" +
		"samples: 1\n"
	if stdout.String() != want {
		t.Fatalf("stdout =\n%s\nwant =\n%s", stdout.String(), want)
	}
}

func TestInspectS3MJSON(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := runInspect([]string{s3mFixturePath(), "--json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("runInspect() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	const want = `{"ok":true,"format":"s3m","title":"One Sample S3M","magic":"SCRM","channels":2,"song_length":1,"restart":0,"orders":[0],"patterns":1,"samples":1}` + "\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestInspectS3MMisnamedMod(t *testing.T) {
	data, err := os.ReadFile(s3mFixturePath())
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	path := filepath.Join(t.TempDir(), "djdancer.mod")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	var stdout, stderr bytes.Buffer
	code := runInspect([]string{path}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("runInspect() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if !bytes.Contains(stdout.Bytes(), []byte("format: s3m\n")) {
		t.Fatalf("stdout = %q, want format s3m", stdout.String())
	}
}
