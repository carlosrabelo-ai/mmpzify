package cli

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func planFixture(name string) string {
	return filepath.Join("..", "..", "..", "testdata", "mod", name)
}

func writePlanMod(t *testing.T, orders []int, patternCount int, cells map[[3]int][4]byte) string {
	t.Helper()
	const channels = 4
	data := make([]byte, 1084+patternCount*64*channels*4)
	copy(data[0:20], "Plan Test")
	data[0x3B6] = byte(len(orders))
	for i, order := range orders {
		data[0x3B8+i] = byte(order)
	}
	copy(data[0x438:0x43C], "M.K.")
	for key, cell := range cells {
		p, row, ch := key[0], key[1], key[2]
		offset := 1084 + (p*64+row)*channels*4 + ch*4
		copy(data[offset:offset+4], cell[:])
	}
	path := filepath.Join(t.TempDir(), "plan.mod")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	return path
}

func TestPlanEffectsOrderFixture(t *testing.T) {
	path := planFixture("effects_order.mod")
	var stdout, stderr bytes.Buffer
	code := runPlan([]string{path}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("runPlan() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	var want strings.Builder
	fmt.Fprintf(&want, "mmpzify plan: %s\n", path)
	want.WriteString("format: mod\n")
	want.WriteString("rows: 80 ticks: 960 bars: 5\n")
	want.WriteString("tempo:\n")
	want.WriteString("  tick 0 bpm 125 speed 6 bpm_lmms 125.0\n")
	want.WriteString("channels:\n")
	for ch := 1; ch <= 4; ch++ {
		fmt.Fprintf(&want, "  CH%d events 0 notes 0\n", ch)
	}
	if got := stdout.String(); got != want.String() {
		t.Fatalf("stdout =\n%s\nwant =\n%s", got, want.String())
	}
}

func TestPlanJSONShape(t *testing.T) {
	path := fixturePath()
	var stdout, stderr bytes.Buffer
	code := runPlan([]string{path, "--json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("runPlan() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	const want = `{"format":"mod","rows":64,"ticks":768,"bars":4,"tempo":[{"tick":0,"bpm":125,"speed":6,"bpm_lmms":125}],"channels":[{"index":1,"events":1,"notes":1,"items":[{"kind":"NOTE_ON","tick":0,"sample":1,"period":428,"duration":768}]},{"index":2,"events":0,"notes":0,"items":[]},{"index":3,"events":0,"notes":0,"items":[]},{"index":4,"events":0,"notes":0,"items":[]}]}` + "\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestPlanUsageErrors(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "unknown flag", args: []string{"--bogus"}, want: "mmpzify: unknown argument: --bogus\n"},
		{name: "missing assume", args: []string{"--assume-channels"}, want: "mmpzify: missing value for --assume-channels\n"},
		{name: "invalid assume", args: []string{"--assume-channels", "abc"}, want: "mmpzify: invalid value for --assume-channels: abc\n"},
		{name: "missing max rows", args: []string{"--max-rows"}, want: "mmpzify: missing value for --max-rows\n"},
		{name: "zero max rows", args: []string{"--max-rows", "0"}, want: "mmpzify: invalid value for --max-rows: 0\n"},
		{name: "invalid max rows", args: []string{"--max-rows", "abc"}, want: "mmpzify: invalid value for --max-rows: abc\n"},
		{name: "two files", args: []string{"a.mod", "b.mod"}, want: "mmpzify: plan accepts one file\n"},
		{name: "no file", args: []string{}, want: "mmpzify: plan requires a file\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := runPlan(tt.args, &stdout, &stderr); code != 2 {
				t.Fatalf("runPlan(%v) = %d, want 2", tt.args, code)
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

func TestPlanMissingFileExitCode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.mod")
	var stdout, stderr bytes.Buffer
	code := runPlan([]string{path}, &stdout, &stderr)
	if code != 3 {
		t.Fatalf("runPlan() = %d, want 3", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	if !strings.HasPrefix(stderr.String(), "mmpzify: ") || !strings.Contains(stderr.String(), "missing.mod") {
		t.Fatalf("stderr = %q, want read error for missing.mod", stderr.String())
	}
}

func TestPlanAssumeChannels(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := runPlan([]string{fixturePath(), "--assume-channels", "1"}, &stdout, &stderr); code != 0 {
		t.Fatalf("runPlan() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "  CH1 events 1 notes 1\n") {
		t.Fatalf("stdout = %q, want CH1 with one note", stdout.String())
	}
	if strings.Contains(stdout.String(), "CH2") {
		t.Fatalf("stdout = %q, must not contain CH2", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := runPlan([]string{fixturePath(), "--assume-channels", "33"}, &stdout, &stderr); code != 4 {
		t.Fatalf("out-of-range runPlan() = %d, want 4", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	const wantStderr = "mmpzify: E_BAD_CHANNELS: channel count 33 outside 1..32\n"
	if stderr.String() != wantStderr {
		t.Fatalf("stderr = %q, want %q", stderr.String(), wantStderr)
	}
}

func TestPlanDXXWrap(t *testing.T) {
	path := writePlanMod(t, []int{0, 1}, 2, map[[3]int][4]byte{
		{1, 0, 0}: {0, 0, 0x0D, 0x00},
	})

	var stdout, stderr bytes.Buffer
	if code := runPlan([]string{path}, &stdout, &stderr); code != 0 {
		t.Fatalf("runPlan() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "W_ORDER_OOB") {
		t.Fatalf("stderr = %q, want W_ORDER_OOB", stderr.String())
	}
	if !strings.Contains(stdout.String(), "rows: 80 ticks: 960 bars: 5\n") {
		t.Fatalf("stdout = %q, want rounded 960 ticks", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := runPlan([]string{path, "--dxx-wrap"}, &stdout, &stderr); code != 0 {
		t.Fatalf("wrapped runPlan() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "W_SONG_LOOP") {
		t.Fatalf("stderr = %q, want W_SONG_LOOP", stderr.String())
	}
	if !strings.Contains(stdout.String(), "rows: 80 ticks: 960 bars: 5\n") {
		t.Fatalf("stdout = %q, want rounded 960 ticks", stdout.String())
	}
}

func TestPlanMaxRowsLimit(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := runPlan([]string{fixturePath(), "--max-rows", "1"}, &stdout, &stderr)
	if code != 7 {
		t.Fatalf("runPlan() = %d, want 7", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	if !strings.Contains(stderr.String(), "E_ROW_LIMIT") {
		t.Fatalf("stderr = %q, want E_ROW_LIMIT", stderr.String())
	}
}

func TestPlanStrict(t *testing.T) {
	path := writePlanMod(t, []int{0}, 1, map[[3]int][4]byte{
		{0, 0, 0}: {0, 0, 0x0F, 0x00},
	})

	var stdout, stderr bytes.Buffer
	if code := runPlan([]string{path}, &stdout, &stderr); code != 0 {
		t.Fatalf("runPlan() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "W_F00") {
		t.Fatalf("stderr = %q, want W_F00", stderr.String())
	}
	if !strings.Contains(stdout.String(), "format: mod\n") {
		t.Fatalf("stdout = %q, want plan output", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := runPlan([]string{path, "--strict"}, &stdout, &stderr); code != 4 {
		t.Fatalf("strict runPlan() = %d, want 4", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("strict stdout = %q, want empty", stdout.String())
	}
	if !strings.Contains(stderr.String(), "W_F00") {
		t.Fatalf("strict stderr = %q, want W_F00", stderr.String())
	}
}
