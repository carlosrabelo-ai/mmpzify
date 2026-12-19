package cli

import (
	"bytes"
	"encoding/json"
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
		if _, err := os.Stat(filepath.Join(dir, "a", "a.mmp")); !os.IsNotExist(err) {
			t.Fatalf("%s a/a.mmp should not be written: %v", flag, err)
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
	if _, err := os.Stat(filepath.Join(dir, "a", "a.mmp")); !os.IsNotExist(err) {
		t.Fatalf("a/a.mmp should not be written before directory pre-check: %v", err)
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

func copyNamedFixture(t *testing.T, dir, fixture, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "mod", fixture))
	if err != nil {
		t.Fatalf("ReadFile(%s) error = %v", fixture, err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("WriteFile(%s) error = %v", name, err)
	}
	return path
}

func TestMultipleInputsDefaultOutputs(t *testing.T) {
	dir := t.TempDir()
	first := copyNamedFixture(t, dir, "one_sample.mod", "first.mod")
	second := copyNamedFixture(t, dir, "one_sample.mod", "second.mod")
	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{first, second}, &stdout, &stderr); code != 0 {
		t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	for _, stem := range []string{"first", "second"} {
		folder := filepath.Join(dir, stem)
		if _, err := os.Stat(filepath.Join(folder, stem+".mmp")); err != nil {
			t.Fatalf("Stat(%s/%s.mmp) error = %v", stem, stem, err)
		}
		if _, err := os.Stat(filepath.Join(folder, stem+"_S01.wav")); err != nil {
			t.Fatalf("Stat(%s WAV) error = %v", stem, err)
		}
	}
}

func TestMultipleInputsMixedLayouts(t *testing.T) {
	dir := t.TempDir()
	first := copyNamedFixture(t, dir, "one_sample.mod", "first.mod")
	fifteen := copyNamedFixture(t, dir, "fifteen_sample.mod", "fifteen.mod")
	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{first, fifteen}, &stdout, &stderr); code != 0 {
		t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	for _, rel := range []string{
		filepath.Join("first", "first.mmp"),
		filepath.Join("first", "first_S01.wav"),
		filepath.Join("fifteen", "fifteen.mmp"),
		filepath.Join("fifteen", "fifteen_S01.wav"),
		filepath.Join("fifteen", "fifteen_S15.wav"),
	} {
		if _, err := os.Stat(filepath.Join(dir, rel)); err != nil {
			t.Fatalf("Stat(%s) error = %v", rel, err)
		}
	}
	if !strings.Contains(stdout.String(), "instrument tracks: 3\n") {
		t.Fatalf("stdout = %q, want 15-sample track summary", stdout.String())
	}
}

func TestMultipleInputsHumanSummaryOrder(t *testing.T) {
	dir := t.TempDir()
	first := copyNamedFixture(t, dir, "one_sample.mod", "first.mod")
	second := copyNamedFixture(t, dir, "one_sample.mod", "second.mod")
	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{first, second}, &stdout, &stderr); code != 0 {
		t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	firstInfo, err := os.Stat(filepath.Join(dir, "first", "first.mmp"))
	if err != nil {
		t.Fatalf("Stat(first) error = %v", err)
	}
	secondInfo, err := os.Stat(filepath.Join(dir, "second", "second.mmp"))
	if err != nil {
		t.Fatalf("Stat(second) error = %v", err)
	}
	block := func(stem string, size int64) string {
		folder := filepath.Join(dir, stem)
		return "convert: wrote " + filepath.Join(folder, stem+".mmp") +
			" (" + itoaTest(int(size)) + " bytes, schema 1.2)\n" +
			"instruments: 1 external -> " + folder + "\n" +
			"instrument tracks: 1\n" +
			"sample variants: 0 (limit 64)\n"
	}
	want := block("first", firstInfo.Size()) + block("second", secondInfo.Size())
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestMultipleInputsSampleDir(t *testing.T) {
	dir := t.TempDir()
	first := copyNamedFixture(t, dir, "one_sample.mod", "first.mod")
	second := copyNamedFixture(t, dir, "one_sample.mod", "second.mod")
	shared := filepath.Join(dir, "shared")
	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{first, second, "--sample-dir", shared}, &stdout, &stderr); code != 0 {
		t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	for _, name := range []string{"first_S01.wav", "second_S01.wav"} {
		if _, err := os.Stat(filepath.Join(shared, name)); err != nil {
			t.Fatalf("Stat(%s) error = %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "first", "first_S01.wav")); !os.IsNotExist(err) {
		t.Fatalf("default per-input sample WAV should not be created: %v", err)
	}
	if strings.Count(stdout.String(), "instruments: 1 external -> "+shared+"\n") != 2 {
		t.Fatalf("stdout = %q, want shared sample dir twice", stdout.String())
	}
	xml, err := os.ReadFile(filepath.Join(dir, "second", "second.mmp"))
	if err != nil {
		t.Fatalf("ReadFile(second/second.mmp) error = %v", err)
	}
	absWav, err := filepath.Abs(filepath.Join(shared, "second_S01.wav"))
	if err != nil {
		t.Fatalf("Abs() error = %v", err)
	}
	if !strings.Contains(string(xml), `src="`+absWav+`"`) {
		t.Fatalf("XML missing shared-dir src %q", absWav)
	}
}

func TestMultipleInputsContinueAfterFailure(t *testing.T) {
	dir := t.TempDir()
	valid := copyNamedFixture(t, dir, "one_sample.mod", "second.mod")
	missing := filepath.Join(dir, "missing.mod")
	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{missing, valid}, &stdout, &stderr); code != 3 {
		t.Fatalf("runConvert() = %d, want 3; stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "missing.mod") {
		t.Fatalf("stderr = %q, want missing input error", stderr.String())
	}
	if !strings.Contains(stdout.String(), "convert: wrote "+filepath.Join(dir, "second", "second.mmp")+" (") {
		t.Fatalf("stdout = %q, want second conversion summary", stdout.String())
	}
	if strings.Contains(stdout.String(), "missing.mmp") {
		t.Fatalf("stdout = %q, should not summarize failed input", stdout.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "second", "second.mmp")); err != nil {
		t.Fatalf("Stat(second/second.mmp) error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "second", "second_S01.wav")); err != nil {
		t.Fatalf("Stat(second WAV) error = %v", err)
	}

	badMagicData, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "mod", "one_sample.mod"))
	if err != nil {
		t.Fatalf("ReadFile(one_sample) error = %v", err)
	}
	copy(badMagicData[0x438:0x43C], "ZZZZ")
	badMagic := filepath.Join(dir, "badmagic.mod")
	if err := os.WriteFile(badMagic, badMagicData, 0o644); err != nil {
		t.Fatalf("WriteFile(badmagic) error = %v", err)
	}
	third := copyNamedFixture(t, dir, "one_sample.mod", "third.mod")
	stdout.Reset()
	stderr.Reset()
	if code := runConvert([]string{badMagic, third}, &stdout, &stderr); code != 4 {
		t.Fatalf("bad-magic runConvert() = %d, want 4; stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "E_BAD_MAGIC") {
		t.Fatalf("stderr = %q, want E_BAD_MAGIC", stderr.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "third", "third.mmp")); err != nil {
		t.Fatalf("Stat(third/third.mmp) error = %v", err)
	}
}

func TestMultipleInputsFirstFailureExitCode(t *testing.T) {
	dir := t.TempDir()
	badData, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "mod", "one_sample.mod"))
	if err != nil {
		t.Fatalf("ReadFile(one_sample) error = %v", err)
	}
	copy(badData[0x438:0x43C], "ZZZZ")
	badMagic := filepath.Join(dir, "bad.mod")
	if err := os.WriteFile(badMagic, badData, 0o644); err != nil {
		t.Fatalf("WriteFile(bad) error = %v", err)
	}
	missing := filepath.Join(dir, "missing.mod")
	valid := copyNamedFixture(t, dir, "one_sample.mod", "valid.mod")

	tests := []struct {
		name string
		args []string
		want int
	}{
		{name: "parse first", args: []string{badMagic, missing, valid, "--overwrite"}, want: 4},
		{name: "missing first", args: []string{missing, badMagic, valid, "--overwrite"}, want: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_ = os.Remove(filepath.Join(dir, "valid", "valid.mmp"))
			var stdout, stderr bytes.Buffer
			if code := runConvert(tt.args, &stdout, &stderr); code != tt.want {
				t.Fatalf("runConvert() = %d, want %d; stderr = %q", code, tt.want, stderr.String())
			}
			if _, err := os.Stat(filepath.Join(dir, "valid", "valid.mmp")); err != nil {
				t.Fatalf("valid input should still convert: %v", err)
			}
		})
	}
}

func TestMultipleInputsOverwritePerFile(t *testing.T) {
	dir := t.TempDir()
	first := copyNamedFixture(t, dir, "one_sample.mod", "first.mod")
	second := copyNamedFixture(t, dir, "one_sample.mod", "second.mod")
	firstOutput := filepath.Join(dir, "first", "first.mmp")
	if err := os.MkdirAll(filepath.Dir(firstOutput), 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.WriteFile(firstOutput, []byte("old"), 0o644); err != nil {
		t.Fatalf("WriteFile(old first/first.mmp) error = %v", err)
	}
	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{first, second}, &stdout, &stderr); code != 5 {
		t.Fatalf("runConvert() = %d, want 5; stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "E_OUTPUT_EXISTS") || !strings.Contains(stderr.String(), firstOutput) {
		t.Fatalf("stderr = %q, want E_OUTPUT_EXISTS for %s", stderr.String(), firstOutput)
	}
	if got, err := os.ReadFile(firstOutput); err != nil || string(got) != "old" {
		t.Fatalf("first.mmp modified on failure: %q err=%v", got, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "first", "first_S01.wav")); !os.IsNotExist(err) {
		t.Fatalf("first sample WAV should not be created: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "second", "second.mmp")); err != nil {
		t.Fatalf("second input should still convert: %v", err)
	}

	stdout.Reset()
	stderr.Reset()
	if code := runConvert([]string{first, second, "--overwrite"}, &stdout, &stderr); code != 0 {
		t.Fatalf("overwrite runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	firstXML, err := os.ReadFile(firstOutput)
	if err != nil {
		t.Fatalf("ReadFile(first.mmp) error = %v", err)
	}
	if !strings.HasPrefix(string(firstXML), `<?xml version="1.0" encoding="UTF-8"?>`) {
		t.Fatalf("first.mmp was not overwritten with XML: %q", firstXML[:minTest(len(firstXML), 40)])
	}
}

func TestMultipleInputsStrictPerFile(t *testing.T) {
	dir := t.TempDir()
	warnData, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "mod", "one_sample.mod"))
	if err != nil {
		t.Fatalf("ReadFile(one_sample) error = %v", err)
	}
	warnData = append(warnData, 0xAA)
	warnInput := filepath.Join(dir, "warn.mod")
	if err := os.WriteFile(warnInput, warnData, 0o644); err != nil {
		t.Fatalf("WriteFile(warn.mod) error = %v", err)
	}
	clean := copyNamedFixture(t, dir, "one_sample.mod", "clean.mod")
	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{warnInput, clean, "--strict"}, &stdout, &stderr); code != 4 {
		t.Fatalf("runConvert() = %d, want 4; stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "W_UNUSED_BYTES") {
		t.Fatalf("stderr = %q, want W_UNUSED_BYTES", stderr.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "warn", "warn.mmp")); !os.IsNotExist(err) {
		t.Fatalf("strict-failed input must not write output: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "clean", "clean.mmp")); err != nil {
		t.Fatalf("clean input should still convert: %v", err)
	}
}

func TestMultipleInputsJSONLines(t *testing.T) {
	dir := t.TempDir()
	first := copyNamedFixture(t, dir, "one_sample.mod", "first.mod")
	second := copyNamedFixture(t, dir, "one_sample.mod", "second.mod")
	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{first, second, "--json"}, &stdout, &stderr); code != 0 {
		t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("JSON lines = %d, want 2\n%s", len(lines), stdout.String())
	}
	for i, line := range lines {
		var result convertResult
		if err := json.Unmarshal([]byte(line), &result); err != nil {
			t.Fatalf("line %d json.Unmarshal() error = %v", i, err)
		}
		stem := "first"
		if i == 1 {
			stem = "second"
		}
		if !result.OK || result.Output != filepath.Join(dir, stem, stem+".mmp") || result.Schema != "1.2" || result.Bytes == 0 {
			t.Fatalf("line %d result = %+v", i, result)
		}
	}
}

func writeWarnFixture(t *testing.T, dir, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "mod", "one_sample.mod"))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	data = append(data, 0xAA)
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	return path
}

func TestMultipleInputsDiagnosticsPrefixed(t *testing.T) {
	dir := t.TempDir()
	first := writeWarnFixture(t, dir, "first.mod")
	second := writeWarnFixture(t, dir, "second.mod")
	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{first, second}, &stdout, &stderr); code != 0 {
		t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	lines := strings.Split(strings.TrimSuffix(stderr.String(), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("stderr lines = %d, want 2: %q", len(lines), stderr.String())
	}
	for i, input := range []string{first, second} {
		prefix := "mmpzify: " + input + ": W_UNUSED_BYTES:"
		if !strings.HasPrefix(lines[i], prefix) {
			t.Fatalf("line %d = %q, want prefix %q", i, lines[i], prefix)
		}
	}
	if strings.Count(stdout.String(), "convert: wrote ") != 2 {
		t.Fatalf("stdout = %q, want both success summaries", stdout.String())
	}
}

func TestMultipleInputsReadErrorPrefixed(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "missing.mod")
	valid := copyNamedFixture(t, dir, "one_sample.mod", "second.mod")
	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{missing, valid}, &stdout, &stderr); code != 3 {
		t.Fatalf("runConvert() = %d, want 3; stderr = %q", code, stderr.String())
	}
	prefix := "mmpzify: " + missing + ": "
	if !strings.HasPrefix(stderr.String(), prefix) {
		t.Fatalf("stderr = %q, want prefix %q", stderr.String(), prefix)
	}
	if !strings.Contains(stderr.String(), "open "+missing) {
		t.Fatalf("stderr = %q, want read error text", stderr.String())
	}
	if !strings.Contains(stdout.String(), "convert: wrote "+filepath.Join(dir, "second", "second.mmp")) {
		t.Fatalf("stdout = %q, want valid input summary", stdout.String())
	}
}

func TestMultipleInputsUsageErrorsUnprefixed(t *testing.T) {
	dir := t.TempDir()
	valid := copyNamedFixture(t, dir, "one_sample.mod", "valid.mod")
	subdir := filepath.Join(dir, "nested")
	if err := os.Mkdir(subdir, 0o755); err != nil {
		t.Fatalf("Mkdir() error = %v", err)
	}
	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "directory", args: []string{valid, subdir}, want: "mmpzify: directory inputs are not supported\n"},
		{name: "unknown flag", args: []string{valid, "--bogus"}, want: "mmpzify: unknown argument: --bogus\n"},
		{name: "output with two inputs", args: []string{valid, valid, "--output", filepath.Join(dir, "out.mmp")}, want: "mmpzify: --output requires a single input\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := runConvert(tt.args, &stdout, &stderr); code != 2 {
				t.Fatalf("runConvert() = %d, want 2; stderr = %q", code, stderr.String())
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

func TestSingleInputDiagnosticsUnchanged(t *testing.T) {
	dir := t.TempDir()
	data := readFixture(t)
	copy(data[0x438:0x43C], "ZZZZ")
	path := filepath.Join(dir, "song.mod")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{path}, &stdout, &stderr); code != 4 {
		t.Fatalf("runConvert() = %d, want 4; stderr = %q", code, stderr.String())
	}
	const want = "mmpzify: E_BAD_MAGIC: unknown MOD magic \"ZZZZ\"\n"
	if stderr.String() != want {
		t.Fatalf("stderr = %q, want %q", stderr.String(), want)
	}
}

func TestMultipleInputsJSONStdoutUnchanged(t *testing.T) {
	dir := t.TempDir()
	first := writeWarnFixture(t, dir, "first.mod")
	second := writeWarnFixture(t, dir, "second.mod")
	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{first, second, "--json"}, &stdout, &stderr); code != 0 {
		t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("JSON lines = %d, want 2\n%s", len(lines), stdout.String())
	}
	for i, line := range lines {
		if !strings.HasPrefix(line, `{"ok":true,"output":"`) {
			t.Fatalf("line %d = %q, want clean JSON object", i, line)
		}
		var result convertResult
		if err := json.Unmarshal([]byte(line), &result); err != nil {
			t.Fatalf("line %d json.Unmarshal() error = %v", i, err)
		}
		stem := "first"
		if i == 1 {
			stem = "second"
		}
		if result.Output != filepath.Join(dir, stem, stem+".mmp") {
			t.Fatalf("line %d output = %q", i, result.Output)
		}
	}
	stderrLines := strings.Split(strings.TrimSuffix(stderr.String(), "\n"), "\n")
	if len(stderrLines) != 2 ||
		!strings.HasPrefix(stderrLines[0], "mmpzify: "+first+": ") ||
		!strings.HasPrefix(stderrLines[1], "mmpzify: "+second+": ") {
		t.Fatalf("stderr = %q, want per-input prefixes", stderr.String())
	}
}
