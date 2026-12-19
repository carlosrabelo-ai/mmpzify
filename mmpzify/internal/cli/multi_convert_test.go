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
		if _, err := os.Stat(filepath.Join(dir, stem+".mmp")); err != nil {
			t.Fatalf("Stat(%s.mmp) error = %v", stem, err)
		}
		sampleDir := filepath.Join(dir, stem+".samples")
		if _, err := os.Stat(filepath.Join(sampleDir, stem+"_S01.wav")); err != nil {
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
		"first.mmp",
		filepath.Join("first.samples", "first_S01.wav"),
		"fifteen.mmp",
		filepath.Join("fifteen.samples", "fifteen_S01.wav"),
		filepath.Join("fifteen.samples", "fifteen_S15.wav"),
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
	firstInfo, err := os.Stat(filepath.Join(dir, "first.mmp"))
	if err != nil {
		t.Fatalf("Stat(first) error = %v", err)
	}
	secondInfo, err := os.Stat(filepath.Join(dir, "second.mmp"))
	if err != nil {
		t.Fatalf("Stat(second) error = %v", err)
	}
	block := func(stem string, size int64) string {
		return "convert: wrote " + filepath.Join(dir, stem+".mmp") +
			" (" + itoaTest(int(size)) + " bytes, schema 1.2)\n" +
			"instruments: 1 external -> " + filepath.Join(dir, stem+".samples") + "\n" +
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
	if _, err := os.Stat(filepath.Join(dir, "first.samples")); !os.IsNotExist(err) {
		t.Fatalf("default per-input sample dir should not be created: %v", err)
	}
	if strings.Count(stdout.String(), "instruments: 1 external -> "+shared+"\n") != 2 {
		t.Fatalf("stdout = %q, want shared sample dir twice", stdout.String())
	}
	xml, err := os.ReadFile(filepath.Join(dir, "second.mmp"))
	if err != nil {
		t.Fatalf("ReadFile(second.mmp) error = %v", err)
	}
	absWav, err := filepath.Abs(filepath.Join(shared, "second_S01.wav"))
	if err != nil {
		t.Fatalf("Abs() error = %v", err)
	}
	if !strings.Contains(string(xml), `src="`+absWav+`"`) {
		t.Fatalf("XML missing shared-dir src %q", absWav)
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
		if !result.OK || result.Output != filepath.Join(dir, stem+".mmp") || result.Schema != "1.2" || result.Bytes == 0 {
			t.Fatalf("line %d result = %+v", i, result)
		}
	}
}
