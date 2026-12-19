package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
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
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	pcm := append([]byte(nil), data[0x200:0x200+512]...)
	for i := range pcm {
		pcm[i] ^= 0x80
	}
	sum := sha256.Sum256(pcm)
	want += fmt.Sprintf("  S01 name=\"bass\" length=512 volume=64 finetune=0 loop=64+128 sha256=%s\n", hex.EncodeToString(sum[:]))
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

func TestPlanS3MFixture(t *testing.T) {
	path := s3mFixturePath()
	var stdout, stderr bytes.Buffer
	code := runPlan([]string{path}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("runPlan() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	want := "mmpzify plan: " + path + "\n" +
		"format: s3m\n" +
		"rows: 64 ticks: 768 bars: 4\n" +
		"tempo:\n" +
		"  tick 0 bpm 125 speed 6 bpm_lmms 125.0\n" +
		"channels:\n" +
		"  CH1 events 2 notes 1\n" +
		"    tick 0 SET_VOLUME value=32\n" +
		"    tick 0 NOTE_ON sample=1 period=428 duration=768\n" +
		"  CH2 events 0 notes 0\n"
	if stdout.String() != want {
		t.Fatalf("stdout =\n%s\nwant =\n%s", stdout.String(), want)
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
