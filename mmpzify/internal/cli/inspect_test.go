package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixturePath() string {
	return filepath.Join("..", "..", "..", "testdata", "mod", "one_sample.mod")
}

func readFixture(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile(fixturePath())
	if err != nil {
		t.Fatalf("ReadFile(fixture) error = %v", err)
	}
	return data
}

func writeTempMod(t *testing.T, data []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "fixture.mod")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	return path
}

func expectedInspect(path, sampleSHA string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "mmpzify inspect: %s\n", path)
	fmt.Fprintln(&b, "format: mod")
	fmt.Fprintln(&b, "title: One Sample")
	fmt.Fprintln(&b, "magic: M.K. channels: 4")
	fmt.Fprintln(&b, "song_length: 1 restart: 0")
	fmt.Fprintln(&b, "orders: 0")
	fmt.Fprintln(&b, "patterns: 1")
	fmt.Fprintln(&b, "samples: 31")
	fmt.Fprintf(&b, "  S01 name=\"bass\" length=512 volume=64 finetune=0 loop=0+512 sha256=%s\n", sampleSHA)
	const emptySHA = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
	for i := 2; i <= 31; i++ {
		fmt.Fprintf(&b, "  S%02d name=%q length=0 volume=0 finetune=0 loop=0+0 sha256=%s\n", i, "", emptySHA)
	}
	return b.String()
}

func TestInspectOneSampleFixture(t *testing.T) {
	data := readFixture(t)
	sum := sha256.Sum256(data[2108:2620])

	var stdout, stderr bytes.Buffer
	path := fixturePath()
	code := runInspect([]string{path}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("runInspect() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	if got, want := stdout.String(), expectedInspect(path, hex.EncodeToString(sum[:])); got != want {
		t.Fatalf("stdout =\n%s\nwant =\n%s", got, want)
	}
}

func TestInspectJSON(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := runInspect([]string{fixturePath(), "--json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("runInspect() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	const want = `{"ok":true,"format":"mod","title":"One Sample","magic":"M.K.","channels":4,"song_length":1,"restart":0,"orders":[0],"patterns":1,"samples":31}` + "\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
	var parsed inspectResult
	if err := json.Unmarshal(stdout.Bytes(), &parsed); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if !parsed.OK || parsed.Samples != 31 {
		t.Fatalf("parsed = %+v, want ok=true samples=31", parsed)
	}
}

func TestInspectBadMagicExitCode(t *testing.T) {
	data := readFixture(t)
	copy(data[0x438:0x43C], "ZZZZ")
	path := writeTempMod(t, data)

	var stdout, stderr bytes.Buffer
	code := runInspect([]string{path}, &stdout, &stderr)
	if code != 4 {
		t.Fatalf("runInspect() = %d, want 4", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	const wantStderr = "mmpzify: E_BAD_MAGIC: unknown MOD magic \"ZZZZ\"\n"
	if stderr.String() != wantStderr {
		t.Fatalf("stderr = %q, want %q", stderr.String(), wantStderr)
	}
}

func TestInspectUnsupportedLayout(t *testing.T) {
	data := readFixture(t)
	copy(data[0x438:0x43C], "FLT8")
	path := writeTempMod(t, data)

	var stdout, stderr bytes.Buffer
	code := runInspect([]string{path}, &stdout, &stderr)
	if code != 4 {
		t.Fatalf("runInspect() = %d, want 4", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	const wantStderr = "mmpzify: E_UNSUPPORTED_LAYOUT: unsupported MOD layout\n"
	if stderr.String() != wantStderr {
		t.Fatalf("stderr = %q, want %q", stderr.String(), wantStderr)
	}
}

func TestInspectUsageErrors(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "unknown flag", args: []string{"--bogus"}, want: "mmpzify: unknown argument: --bogus\n"},
		{name: "missing value", args: []string{"--assume-channels"}, want: "mmpzify: missing value for --assume-channels\n"},
		{name: "invalid value", args: []string{"--assume-channels", "abc"}, want: "mmpzify: invalid value for --assume-channels: abc\n"},
		{name: "two files", args: []string{"a.mod", "b.mod"}, want: "mmpzify: inspect accepts one file\n"},
		{name: "no file", args: []string{}, want: "mmpzify: inspect requires a file\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := runInspect(tt.args, &stdout, &stderr); code != 2 {
				t.Fatalf("runInspect(%v) = %d, want 2", tt.args, code)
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

func TestInspectMissingFileExitCode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.mod")
	var stdout, stderr bytes.Buffer
	code := runInspect([]string{path}, &stdout, &stderr)
	if code != 3 {
		t.Fatalf("runInspect() = %d, want 3", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	if !strings.HasPrefix(stderr.String(), "mmpzify: ") || !strings.Contains(stderr.String(), "missing.mod") {
		t.Fatalf("stderr = %q, want read error for missing.mod", stderr.String())
	}
}

func TestInspectStrict(t *testing.T) {
	clean := fixturePath()
	var stdout, stderr bytes.Buffer
	if code := runInspect([]string{clean, "--strict"}, &stdout, &stderr); code != 0 {
		t.Fatalf("clean strict runInspect() = %d, want 0; stderr = %q", code, stderr.String())
	}

	data := readFixture(t)
	data[0x14+0x19] = 99
	path := writeTempMod(t, data)

	stdout.Reset()
	stderr.Reset()
	if code := runInspect([]string{path}, &stdout, &stderr); code != 0 {
		t.Fatalf("warning runInspect() = %d, want 0; stderr = %q", code, stderr.String())
	}
	const wantWarning = "mmpzify: W_VOLUME_CLAMPED: sample 1 volume 99 clamped to 64\n"
	if stderr.String() != wantWarning {
		t.Fatalf("stderr = %q, want %q", stderr.String(), wantWarning)
	}

	stdout.Reset()
	stderr.Reset()
	if code := runInspect([]string{path, "--strict"}, &stdout, &stderr); code != 4 {
		t.Fatalf("strict warning runInspect() = %d, want 4", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("strict stdout = %q, want empty", stdout.String())
	}
	if stderr.String() != wantWarning {
		t.Fatalf("strict stderr = %q, want %q", stderr.String(), wantWarning)
	}
}

func TestInspectAssumeChannels(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := runInspect([]string{fixturePath(), "--assume-channels", "6"}, &stdout, &stderr); code != 0 {
		t.Fatalf("runInspect() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "magic: M.K. channels: 6\n") {
		t.Fatalf("stdout = %q, want assumed channel count", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := runInspect([]string{fixturePath(), "--assume-channels", "33"}, &stdout, &stderr); code != 4 {
		t.Fatalf("out-of-range runInspect() = %d, want 4", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	const wantStderr = "mmpzify: E_BAD_CHANNELS: channel count 33 outside 1..32\n"
	if stderr.String() != wantStderr {
		t.Fatalf("stderr = %q, want %q", stderr.String(), wantStderr)
	}
}

func TestInspectTruncatedSampleWarning(t *testing.T) {
	path := filepath.Join("..", "..", "..", "testdata", "mod", "truncated_sample.mod")
	var stdout, stderr bytes.Buffer
	code := runInspect([]string{path}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("runInspect() = %d, want 0; stderr = %q", code, stderr.String())
	}
	const wantStderr = "mmpzify: W_SAMPLE_TRUNCATED: sample 1 truncated: got 412 of 512 bytes\n"
	if stderr.String() != wantStderr {
		t.Fatalf("stderr = %q, want %q", stderr.String(), wantStderr)
	}
	if !strings.Contains(stdout.String(), "patterns: 1\n") {
		t.Fatalf("stdout = %q, want patterns line", stdout.String())
	}
}

func TestInspectTruncatedPatternsExitCode(t *testing.T) {
	data := readFixture(t)
	data[0x3B8] = 1
	path := writeTempMod(t, data)

	var stdout, stderr bytes.Buffer
	code := runInspect([]string{path}, &stdout, &stderr)
	if code != 4 {
		t.Fatalf("runInspect() = %d, want 4", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	if !strings.Contains(stderr.String(), "E_TRUNCATED_PATTERNS") {
		t.Fatalf("stderr = %q, want E_TRUNCATED_PATTERNS", stderr.String())
	}
}
