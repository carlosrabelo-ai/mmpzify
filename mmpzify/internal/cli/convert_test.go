package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConvertDefaultOutputFolder(t *testing.T) {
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

	output := filepath.Join(dir, "song", "song.mmp")
	info, err := os.Stat(output)
	if err != nil {
		t.Fatalf("Stat(output) error = %v", err)
	}
	sampleDir := filepath.Join(dir, "song")
	if _, err := os.Stat(filepath.Join(sampleDir, "song_S01.wav")); err != nil {
		t.Fatalf("Stat(WAV) error = %v", err)
	}
	wantStdout := "convert: wrote " + output + " (" + itoaTest(int(info.Size())) + " bytes, schema 1.2)\ninstruments: 1 external -> " + sampleDir + "\ninstrument tracks: 1\nsample variants: 0 (limit 64)\n"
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
	if strings.Count(text, `<track type="0"`) != 1 {
		t.Fatalf("track count = %d, want 1", strings.Count(text, `<track type="0"`))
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
			if _, err := os.Stat(filepath.Join(dir, "song", "song.mmp")); !os.IsNotExist(err) {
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

func TestConvertUsageErrors(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "unknown flag", args: []string{"--bogus"}, want: "mmpzify: unknown argument: --bogus\n"},
		{name: "missing output", args: []string{"--output"}, want: "mmpzify: missing value for --output\n"},
		{name: "missing interp", args: []string{"--interp"}, want: "mmpzify: missing value for --interp\n"},
		{name: "invalid interp", args: []string{"--interp", "3"}, want: "mmpzify: invalid value for --interp: 3\n"},
		{name: "non numeric interp", args: []string{"--interp", "abc"}, want: "mmpzify: invalid value for --interp: abc\n"},
		{name: "missing assume", args: []string{"--assume-channels"}, want: "mmpzify: missing value for --assume-channels\n"},
		{name: "invalid assume", args: []string{"--assume-channels", "abc"}, want: "mmpzify: invalid value for --assume-channels: abc\n"},
		{name: "missing max rows", args: []string{"--max-rows"}, want: "mmpzify: missing value for --max-rows\n"},
		{name: "zero max rows", args: []string{"--max-rows", "0"}, want: "mmpzify: invalid value for --max-rows: 0\n"},
		{name: "invalid max rows", args: []string{"--max-rows", "abc"}, want: "mmpzify: invalid value for --max-rows: abc\n"},
		{name: "two inputs with output", args: []string{"a.mod", "b.mod", "--output", "out.mmp"}, want: "mmpzify: --output requires a single input\n"},
		{name: "no input", args: []string{}, want: "mmpzify: convert requires an input\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := runConvert(tt.args, &stdout, &stderr); code != 2 {
				t.Fatalf("runConvert(%v) = %d, want 2", tt.args, code)
			}
			if stdout.Len() != 0 {
				t.Fatalf("stdout = %q, want empty", stdout.String())
			}
			if stderr.String() != tt.want {
				t.Fatalf("stderr = %q, want %q", stderr.String(), tt.want)
			}
		})
	}
}

func TestConvertMissingInputExitCode(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "missing.mod")
	output := filepath.Join(dir, "out.mmp")

	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{input, "--output", output}, &stdout, &stderr); code != 3 {
		t.Fatalf("runConvert() = %d, want 3", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	if !strings.HasPrefix(stderr.String(), "mmpzify: ") || !strings.Contains(stderr.String(), "missing.mod") {
		t.Fatalf("stderr = %q, want read error for missing.mod", stderr.String())
	}
}

func TestConvertDirectoryInputRejected(t *testing.T) {
	dir := t.TempDir()
	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{dir}, &stdout, &stderr); code != 2 {
		t.Fatalf("runConvert() = %d, want 2", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	const want = "mmpzify: directory inputs are not supported\n"
	if stderr.String() != want {
		t.Fatalf("stderr = %q, want %q", stderr.String(), want)
	}
}

func TestConvertInterpOption(t *testing.T) {
	dir := t.TempDir()
	input := writeConvertInput(t, dir, "song.mod")
	for _, interp := range []int{0, 1, 2} {
		output := filepath.Join(dir, "interp-"+itoaTest(interp)+".mmp")
		var stdout, stderr bytes.Buffer
		args := []string{input, "--output", output, "--interp", itoaTest(interp)}
		if code := runConvert(args, &stdout, &stderr); code != 0 {
			t.Fatalf("runConvert(%v) = %d, want 0; stderr = %q", args, code, stderr.String())
		}
		data, err := os.ReadFile(output)
		if err != nil {
			t.Fatalf("ReadFile() error = %v", err)
		}
		want := `interp="` + itoaTest(interp) + `"`
		if !strings.Contains(string(data), want) {
			t.Fatalf("interp %d: output missing %q", interp, want)
		}
	}
}

func TestConvertAssumeChannelsAndDXXWrap(t *testing.T) {
	t.Run("assume channels", func(t *testing.T) {
		dir := t.TempDir()
		input := writeConvertInput(t, dir, "song.mod")
		output := filepath.Join(dir, "out.mmp")
		var stdout, stderr bytes.Buffer
		if code := runConvert([]string{input, "--output", output, "--assume-channels", "1"}, &stdout, &stderr); code != 0 {
			t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
		}
		if !strings.Contains(stdout.String(), "instrument tracks: 1\n") {
			t.Fatalf("stdout = %q, want 1 instrument track", stdout.String())
		}
		data, err := os.ReadFile(output)
		if err != nil {
			t.Fatalf("ReadFile() error = %v", err)
		}
		if strings.Count(string(data), `<track type="0"`) != 1 {
			t.Fatalf("placeholder tracks != 1: %s", data)
		}
	})

	t.Run("dxx wrap", func(t *testing.T) {
		dir := t.TempDir()
		input := writePlanMod(t, []int{0, 1}, 2, map[[3]int][4]byte{
			{1, 0, 0}: {0, 0, 0x0D, 0x00},
		})
		output := filepath.Join(dir, "out.mmp")

		var stdout, stderr bytes.Buffer
		if code := runConvert([]string{input, "--output", output}, &stdout, &stderr); code != 0 {
			t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
		}
		if !strings.Contains(stderr.String(), "W_ORDER_OOB") {
			t.Fatalf("stderr = %q, want W_ORDER_OOB", stderr.String())
		}

		output2 := filepath.Join(dir, "out2.mmp")
		stdout.Reset()
		stderr.Reset()
		if code := runConvert([]string{input, "--output", output2, "--dxx-wrap"}, &stdout, &stderr); code != 0 {
			t.Fatalf("wrapped runConvert() = %d, want 0; stderr = %q", code, stderr.String())
		}
		if !strings.Contains(stderr.String(), "W_SONG_LOOP") {
			t.Fatalf("stderr = %q, want W_SONG_LOOP", stderr.String())
		}
	})
}

func TestConvertMaxRowsLimit(t *testing.T) {
	dir := t.TempDir()
	input := writeConvertInput(t, dir, "song.mod")
	output := filepath.Join(dir, "out.mmp")
	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{input, "--output", output, "--max-rows", "1"}, &stdout, &stderr); code != 7 {
		t.Fatalf("runConvert() = %d, want 7", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	if !strings.Contains(stderr.String(), "E_ROW_LIMIT") {
		t.Fatalf("stderr = %q, want E_ROW_LIMIT", stderr.String())
	}
	if _, err := os.Stat(output); !os.IsNotExist(err) {
		t.Fatalf("output should not exist: %v", err)
	}
}

func TestConvertHumanSummary(t *testing.T) {
	dir := t.TempDir()
	input := writeConvertInput(t, dir, "song.mod")
	output := filepath.Join(dir, "out.mmp")
	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{input, "--output", output}, &stdout, &stderr); code != 0 {
		t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	info, err := os.Stat(output)
	if err != nil {
		t.Fatalf("Stat() error = %v", err)
	}
	sampleDir := strings.TrimSuffix(output, filepath.Ext(output)) + ".samples"
	want := "convert: wrote " + output + " (" + itoaTest(int(info.Size())) + " bytes, schema 1.2)\ninstruments: 1 external -> " + sampleDir + "\ninstrument tracks: 1\nsample variants: 0 (limit 64)\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestConvertParseErrorExitCode(t *testing.T) {
	dir := t.TempDir()
	input := writeConvertInput(t, dir, "song.mod")
	data, err := os.ReadFile(input)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	copy(data[0x438:0x43C], "ZZZZ")
	if err := os.WriteFile(input, data, 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	output := filepath.Join(dir, "out.mmp")

	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{input, "--output", output}, &stdout, &stderr); code != 4 {
		t.Fatalf("runConvert() = %d, want 4", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	if !strings.Contains(stderr.String(), "E_BAD_MAGIC") {
		t.Fatalf("stderr = %q, want E_BAD_MAGIC", stderr.String())
	}
	if _, err := os.Stat(output); !os.IsNotExist(err) {
		t.Fatalf("output should not exist: %v", err)
	}
}

func TestConvertWriteFailureExitCode(t *testing.T) {
	dir := t.TempDir()
	input := writeConvertInput(t, dir, "song.mod")
	output := filepath.Join(dir, "out.mmp")
	if err := os.Mkdir(output, 0o755); err != nil {
		t.Fatalf("Mkdir() error = %v", err)
	}

	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{input, "--output", output, "--overwrite"}, &stdout, &stderr); code != 5 {
		t.Fatalf("runConvert() = %d, want 5", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	if !strings.HasPrefix(stderr.String(), "mmpzify: ") {
		t.Fatalf("stderr = %q, want error line", stderr.String())
	}
}

func TestConvertSafetyLimitExitCode(t *testing.T) {
	dir := t.TempDir()
	input := writeConvertInput(t, dir, "song.mod")
	output := filepath.Join(dir, "out.mmp")
	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{input, "--output", output, "--max-rows", "1"}, &stdout, &stderr); code != 7 {
		t.Fatalf("runConvert() = %d, want 7", code)
	}
	if !strings.Contains(stderr.String(), "E_ROW_LIMIT") {
		t.Fatalf("stderr = %q, want E_ROW_LIMIT", stderr.String())
	}
}

func TestConvertJSON(t *testing.T) {
	t.Run("clean output", func(t *testing.T) {
		dir := t.TempDir()
		input := writeConvertInput(t, dir, "song.mod")
		output := filepath.Join(dir, "out.mmp")
		var stdout, stderr bytes.Buffer
		if code := runConvert([]string{input, "--output", output, "--json"}, &stdout, &stderr); code != 0 {
			t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
		}
		if stderr.Len() != 0 {
			t.Fatalf("stderr = %q, want empty", stderr.String())
		}
		info, err := os.Stat(output)
		if err != nil {
			t.Fatalf("Stat() error = %v", err)
		}
		const wantPrefix = `{"ok":true,"output":"`
		if !strings.HasPrefix(stdout.String(), wantPrefix) {
			t.Fatalf("stdout = %q, want JSON object", stdout.String())
		}
		if !strings.Contains(stdout.String(), `"schema":"1.2"`) {
			t.Fatalf("stdout = %q, want schema 1.2", stdout.String())
		}
		if !strings.Contains(stdout.String(), `"bytes":`+itoaTest(int(info.Size()))) {
			t.Fatalf("stdout = %q, want bytes %d", stdout.String(), info.Size())
		}
		if !strings.HasSuffix(stdout.String(), `,"warnings":[]}`+"\n") {
			t.Fatalf("stdout = %q, want empty warnings array", stdout.String())
		}
		var result convertResult
		if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
			t.Fatalf("JSON decode error = %v", err)
		}
		if !result.OK || result.Output != output || result.Schema != "1.2" || result.Bytes != int(info.Size()) {
			t.Fatalf("result = %+v, want ok/output/schema/bytes", result)
		}
		if result.Warnings == nil || len(result.Warnings) != 0 {
			t.Fatalf("warnings = %v, want empty non-nil", result.Warnings)
		}
	})

	t.Run("with warning", func(t *testing.T) {
		dir := t.TempDir()
		input := writeConvertInput(t, dir, "song.mod")
		data, err := os.ReadFile(input)
		if err != nil {
			t.Fatalf("ReadFile() error = %v", err)
		}
		data[0x14+0x19] = 99
		if err := os.WriteFile(input, data, 0o644); err != nil {
			t.Fatalf("WriteFile() error = %v", err)
		}
		output := filepath.Join(dir, "out.mmp")
		var stdout, stderr bytes.Buffer
		if code := runConvert([]string{input, "--output", output, "--json"}, &stdout, &stderr); code != 0 {
			t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
		}
		if !strings.Contains(stderr.String(), "W_VOLUME_CLAMPED") {
			t.Fatalf("stderr = %q, want W_VOLUME_CLAMPED", stderr.String())
		}
		var result convertResult
		if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
			t.Fatalf("JSON decode error = %v", err)
		}
		if len(result.Warnings) != 1 || result.Warnings[0] != "W_VOLUME_CLAMPED" {
			t.Fatalf("warnings = %v, want [W_VOLUME_CLAMPED]", result.Warnings)
		}
	})
}

func TestConvertStrict(t *testing.T) {
	t.Run("clean input", func(t *testing.T) {
		dir := t.TempDir()
		input := writeConvertInput(t, dir, "song.mod")
		output := filepath.Join(dir, "out.mmp")
		var stdout, stderr bytes.Buffer
		if code := runConvert([]string{input, "--output", output, "--strict"}, &stdout, &stderr); code != 0 {
			t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
		}
		if _, err := os.Stat(output); err != nil {
			t.Fatalf("Stat(output) error = %v", err)
		}
	})

	t.Run("parser warning", func(t *testing.T) {
		dir := t.TempDir()
		input := writeConvertInput(t, dir, "song.mod")
		data, err := os.ReadFile(input)
		if err != nil {
			t.Fatalf("ReadFile() error = %v", err)
		}
		data[0x14+0x19] = 99
		if err := os.WriteFile(input, data, 0o644); err != nil {
			t.Fatalf("WriteFile() error = %v", err)
		}
		output := filepath.Join(dir, "out.mmp")
		var stdout, stderr bytes.Buffer
		if code := runConvert([]string{input, "--output", output, "--strict"}, &stdout, &stderr); code != 4 {
			t.Fatalf("runConvert() = %d, want 4", code)
		}
		if stdout.Len() != 0 {
			t.Fatalf("stdout = %q, want empty", stdout.String())
		}
		if !strings.Contains(stderr.String(), "W_VOLUME_CLAMPED") {
			t.Fatalf("stderr = %q, want W_VOLUME_CLAMPED", stderr.String())
		}
		if _, err := os.Stat(output); !os.IsNotExist(err) {
			t.Fatalf("output should not exist: %v", err)
		}
	})

	t.Run("sequencer warning", func(t *testing.T) {
		dir := t.TempDir()
		input := writePlanMod(t, []int{0}, 1, map[[3]int][4]byte{
			{0, 0, 0}: {0, 0, 0x0F, 0x00},
		})
		output := filepath.Join(dir, "out.mmp")
		var stdout, stderr bytes.Buffer
		if code := runConvert([]string{input, "--output", output, "--strict"}, &stdout, &stderr); code != 4 {
			t.Fatalf("runConvert() = %d, want 4", code)
		}
		if stdout.Len() != 0 {
			t.Fatalf("stdout = %q, want empty", stdout.String())
		}
		if !strings.Contains(stderr.String(), "W_F00") {
			t.Fatalf("stderr = %q, want W_F00", stderr.String())
		}
		if _, err := os.Stat(output); !os.IsNotExist(err) {
			t.Fatalf("output should not exist: %v", err)
		}
	})
}
