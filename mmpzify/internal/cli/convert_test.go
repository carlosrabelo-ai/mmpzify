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

func writeConvertInput(t *testing.T, dir, name string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, readFixture(t), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	return path
}

func TestConvertOutputFlag(t *testing.T) {
	tests := []struct {
		name       string
		flag       string
		outputName string
	}{
		{name: "long output", flag: "--output", outputName: "custom.mmp"},
		{name: "short output", flag: "-o", outputName: "custom2.mmp"},
		{name: "uppercase extension", flag: "--output", outputName: "custom3.MMP"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			input := writeConvertInput(t, dir, "song.mod")
			output := filepath.Join(dir, tt.outputName)
			var stdout, stderr bytes.Buffer
			if code := runConvert([]string{input, tt.flag, output}, &stdout, &stderr); code != 0 {
				t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
			}
			if stderr.Len() != 0 {
				t.Fatalf("stderr = %q, want empty", stderr.String())
			}
			if _, err := os.Stat(output); err != nil {
				t.Fatalf("Stat(output) error = %v", err)
			}
			if _, err := os.Stat(filepath.Join(dir, "song.mmp")); !os.IsNotExist(err) {
				t.Fatalf("default output was written despite %s: %v", tt.flag, err)
			}
			if !strings.HasPrefix(stdout.String(), "convert: wrote "+output+" (") {
				t.Fatalf("stdout = %q, want wrote %s", stdout.String(), output)
			}
		})
	}
}

func TestConvertRejectsNonMMP(t *testing.T) {
	dir := t.TempDir()
	input := writeConvertInput(t, dir, "song.mod")
	output := filepath.Join(dir, "song.xml")

	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{input, "--output", output}, &stdout, &stderr); code != 2 {
		t.Fatalf("runConvert() = %d, want 2", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	want := "mmpzify: E_BAD_FORMAT: output path must end with .mmp: " + output + "\n"
	if stderr.String() != want {
		t.Fatalf("stderr = %q, want %q", stderr.String(), want)
	}
	if _, err := os.Stat(output); !os.IsNotExist(err) {
		t.Fatalf("output should not exist: %v", err)
	}
}

func TestConvertRejectsMMPZ(t *testing.T) {
	dir := t.TempDir()
	input := writeConvertInput(t, dir, "song.mod")
	output := filepath.Join(dir, "song.mmpz")

	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{input, "--output", output}, &stdout, &stderr); code != 2 {
		t.Fatalf("runConvert() = %d, want 2", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	want := "mmpzify: E_BAD_FORMAT: output path must end with .mmp: " + output + "\n"
	if stderr.String() != want {
		t.Fatalf("stderr = %q, want %q", stderr.String(), want)
	}
	if _, err := os.Stat(output); !os.IsNotExist(err) {
		t.Fatalf("output should not exist: %v", err)
	}
}

func TestOutputIsInputRejected(t *testing.T) {
	dir := t.TempDir()
	path := writeConvertInput(t, dir, "song.mmp")
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}

	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{path, "--output", path}, &stdout, &stderr); code != 2 {
		t.Fatalf("runConvert() = %d, want 2", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	const want = "mmpzify: E_OUTPUT_IS_INPUT: output resolves to the input file\n"
	if stderr.String() != want {
		t.Fatalf("stderr = %q, want %q", stderr.String(), want)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if !bytes.Equal(after, original) {
		t.Fatal("input file was modified")
	}
}

func TestOverwriteRequired(t *testing.T) {
	dir := t.TempDir()
	input := writeConvertInput(t, dir, "song.mod")
	output := filepath.Join(dir, "song.mmp")
	if err := os.WriteFile(output, []byte("old"), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{input, "--output", output}, &stdout, &stderr); code != 5 {
		t.Fatalf("runConvert() = %d, want 5", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	want := "mmpzify: E_OUTPUT_EXISTS: output " + output + " already exists\n"
	if stderr.String() != want {
		t.Fatalf("stderr = %q, want %q", stderr.String(), want)
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(data) != "old" {
		t.Fatalf("output = %q, want old", data)
	}
}

func TestConvertOverwriteSuccess(t *testing.T) {
	dir := t.TempDir()
	input := writeConvertInput(t, dir, "song.mod")
	output := filepath.Join(dir, "song.mmp")
	if err := os.WriteFile(output, []byte("old"), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{input, "--output", output, "--overwrite"}, &stdout, &stderr); code != 0 {
		t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if !strings.HasPrefix(string(data), `<?xml version="1.0" encoding="UTF-8"?>`) {
		t.Fatalf("output was not replaced with XML: %q", data)
	}
	if !strings.HasPrefix(stdout.String(), "convert: wrote "+output+" (") {
		t.Fatalf("stdout = %q, want wrote summary", stdout.String())
	}
}
