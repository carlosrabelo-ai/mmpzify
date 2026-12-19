package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMultipleInputsOutputFlagRejected(t *testing.T) {
	dir := t.TempDir()
	first := writeConvertInput(t, dir, "a.mod")
	second := writeConvertInput(t, dir, "b.mod")
	for _, flag := range []string{"--output", "-o"} {
		output := filepath.Join(dir, "out.mmp")
		var stdout, stderr bytes.Buffer
		if code := runConvert([]string{first, second, flag, output}, &stdout, &stderr); code != 2 {
			t.Fatalf("%s runConvert() = %d, want 2; stderr = %q", flag, code, stderr.String())
		}
		if stdout.Len() != 0 {
			t.Fatalf("%s stdout = %q, want empty", flag, stdout.String())
		}
		const want = "mmpzify: --output requires a single input\n"
		if stderr.String() != want {
			t.Fatalf("%s stderr = %q, want %q", flag, stderr.String(), want)
		}
		if _, err := os.Stat(output); !os.IsNotExist(err) {
			t.Fatalf("%s output should not be written: %v", flag, err)
		}
		if _, err := os.Stat(filepath.Join(dir, "a.mmp")); !os.IsNotExist(err) {
			t.Fatalf("%s a.mmp should not be written: %v", flag, err)
		}
	}
}

func TestMultipleInputsDirectoryRejected(t *testing.T) {
	dir := t.TempDir()
	valid := writeConvertInput(t, dir, "a.mod")
	subdir := filepath.Join(dir, "nested")
	if err := os.Mkdir(subdir, 0o755); err != nil {
		t.Fatalf("Mkdir() error = %v", err)
	}
	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{valid, subdir}, &stdout, &stderr); code != 2 {
		t.Fatalf("runConvert() = %d, want 2; stderr = %q", code, stderr.String())
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	const want = "mmpzify: directory inputs are not supported\n"
	if stderr.String() != want {
		t.Fatalf("stderr = %q, want %q", stderr.String(), want)
	}
	if _, err := os.Stat(filepath.Join(dir, "a.mmp")); !os.IsNotExist(err) {
		t.Fatalf("a.mmp should not be written before directory pre-check: %v", err)
	}
}

func TestSingleInputUnchanged(t *testing.T) {
	dir := t.TempDir()
	input := writeConvertInput(t, dir, "song.mod")
	output := filepath.Join(dir, "custom.mmp")
	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{input, "--output", output}, &stdout, &stderr); code != 0 {
		t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	if _, err := os.Stat(output); err != nil {
		t.Fatalf("Stat(output) error = %v", err)
	}
	if !strings.Contains(stdout.String(), "convert: wrote "+output+" (") {
		t.Fatalf("stdout = %q, want wrote summary for %s", stdout.String(), output)
	}
}
