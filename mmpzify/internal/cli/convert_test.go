package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConvertDefaultOutputBesideInput(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "song.mod")
	if err := os.WriteFile(input, readFixture(t), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := runConvert([]string{input}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}

	output := filepath.Join(dir, "song.mmp")
	info, err := os.Stat(output)
	if err != nil {
		t.Fatalf("Stat(output) error = %v", err)
	}
	wantStdout := "convert: wrote " + output + " (" + itoaTest(int(info.Size())) + " bytes, schema 1.2)\ninstrument tracks: 4\n"
	if stdout.String() != wantStdout {
		t.Fatalf("stdout = %q, want %q", stdout.String(), wantStdout)
	}

	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("ReadFile(output) error = %v", err)
	}
	text := string(data)
	if !strings.HasPrefix(text, `<?xml version="1.0" encoding="UTF-8"?>`+"\n"+`<!DOCTYPE lmms-project>`+"\n") {
		t.Fatalf("output missing XML header: %q", text[:minTest(len(text), 80)])
	}
	if !strings.Contains(text, `<lmms-project creator="mmpzify" creatorversion="1.2.2" version="1.0" type="song">`) {
		t.Fatalf("output missing root attributes: %s", text)
	}
	if strings.Count(text, `<track type="0"`) != 4 {
		t.Fatalf("placeholder track count = %d, want 4", strings.Count(text, `<track type="0"`))
	}
}

func itoaTest(value int) string {
	if value == 0 {
		return "0"
	}
	var digits [20]byte
	i := len(digits)
	for value > 0 {
		i--
		digits[i] = byte('0' + value%10)
		value /= 10
	}
	return string(digits[i:])
}

func minTest(a, b int) int {
	if a < b {
		return a
	}
	return b
}
