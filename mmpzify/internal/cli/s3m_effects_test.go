package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func s3mExtendedEffectsFixturePath() string {
	return filepath.Join("..", "..", "..", "testdata", "s3m", "effects_extended.s3m")
}

func copyS3MEffectsFixture(t *testing.T, dir, name string) (string, []byte) {
	t.Helper()
	data, err := os.ReadFile(s3mExtendedEffectsFixturePath())
	if err != nil {
		t.Fatalf("ReadFile(fixture) error = %v", err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	return path, data
}

func TestPlanS3MExtendedEffects(t *testing.T) {
	path := s3mExtendedEffectsFixturePath()
	var stdout, stderr bytes.Buffer
	code := runPlan([]string{path, "--json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("runPlan() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "W_EFFECT_UNSUPPORTED") ||
		!strings.Contains(stderr.String(), "S3M effect 0D is not supported") {
		t.Fatalf("stderr = %q, want unsupported M warning", stderr.String())
	}
	var result planJSON
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		t.Fatalf("Unmarshal() error = %v; stdout = %q", err, stdout.String())
	}
	if result.Format != "s3m" || len(result.Channels) != 1 {
		t.Fatalf("plan result = %+v, want s3m with one channel", result)
	}
	channel := result.Channels[0]
	if channel.Events != 6 || channel.Notes != 5 || len(channel.Items) != 6 {
		t.Fatalf("channel = %+v, want 6 events 5 notes", channel)
	}
	want := []struct {
		kind     string
		tick     int
		duration int
		period   int
		pan      int
		value    float64
	}{
		{"NOTE_ON", 0, 52, 428, -100, 0},
		{"NOTE_ON", 52, 4, 428, -100, 0},
		{"NOTE_ON", 56, 82, 428, -100, 0},
		{"NOTE_ON", 148, 8, 340, 33, 0},
		{"SET_VOLUME", 156, 0, 0, 0, 32},
		{"NOTE_ON", 156, 612, 428, 33, 0},
	}
	for i, tt := range want {
		item := channel.Items[i]
		if item.Kind != tt.kind || item.Tick != tt.tick {
			t.Fatalf("item %d = %+v, want kind %s tick %d", i, item, tt.kind, tt.tick)
		}
		if tt.kind == "NOTE_ON" {
			if item.Duration != tt.duration || item.Period != tt.period || item.Pan != tt.pan || item.Sample != 1 {
				t.Fatalf("item %d = %+v, want duration %d period %d pan %d", i, item, tt.duration, tt.period, tt.pan)
			}
		} else if item.Value != tt.value {
			t.Fatalf("item %d = %+v, want volume %v", i, item, tt.value)
		}
	}

	var humanOut, humanErr bytes.Buffer
	if code := runPlan([]string{path}, &humanOut, &humanErr); code != 0 {
		t.Fatalf("runPlan(human) = %d, want 0; stderr = %q", code, humanErr.String())
	}
	for _, wantLine := range []string{
		"  CH1 events 6 notes 5\n",
		"    tick 0 NOTE_ON sample=1 period=428 duration=52\n",
		"    tick 52 NOTE_ON sample=1 period=428 duration=4\n",
		"    tick 148 NOTE_ON sample=1 period=340 duration=8\n",
		"    tick 156 SET_VOLUME value=32\n",
		"    tick 156 NOTE_ON sample=1 period=428 duration=612\n",
	} {
		if !strings.Contains(humanOut.String(), wantLine) {
			t.Fatalf("stdout =\n%s\nmissing %q", humanOut.String(), wantLine)
		}
	}
}

func TestConvertS3MExtendedEffects(t *testing.T) {
	dir := t.TempDir()
	input, _ := copyS3MEffectsFixture(t, dir, "effects_extended.s3m")
	output := filepath.Join(dir, "ext.mmp")
	var stdout, stderr bytes.Buffer
	code := runConvert([]string{input, "--output", output}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "W_EFFECT_UNSUPPORTED") ||
		!strings.Contains(stderr.String(), "S3M effect 0D is not supported") {
		t.Fatalf("stderr = %q, want unsupported M warning", stderr.String())
	}
	for _, wantLine := range []string{
		"convert: wrote " + output,
		"instruments: 1 external -> " + filepath.Join(dir, "ext.samples"),
		"instrument tracks: 1\n",
		"sample variants: 0 (limit 64)\n",
	} {
		if !strings.Contains(stdout.String(), wantLine) {
			t.Fatalf("stdout = %q, missing %q", stdout.String(), wantLine)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "ext.samples", "effects_extended_S01.wav")); err != nil {
		t.Fatalf("Stat(WAV) error = %v", err)
	}
	xml, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("ReadFile(output) error = %v", err)
	}
	text := string(xml)
	for _, want := range []string{
		`<note key="57" vol="100" pan="0" len="52" pos="0">`,
		`<note key="57" vol="100" pan="0" len="4" pos="52"/>`,
		`<note key="57" vol="100" pan="0" len="82" pos="56">`,
		`<note key="61" vol="100" pan="0" len="8" pos="148">`,
		`<detuning pos="0" len="52" name="Note detuning" prog="1"`,
		`<automationpattern pos="0" len="768" name="amp" prog="1"`,
		`<automationpattern pos="0" len="768" name="pan" prog="0"`,
		`<time pos="120" value="33"/>`,
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("XML missing %q", want)
		}
	}
}

func TestS3MUnsupportedCommandWarning(t *testing.T) {
	path := s3mExtendedEffectsFixturePath()
	var stdout, stderr bytes.Buffer
	code := runPlan([]string{path}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("runPlan() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "mmpzify: W_EFFECT_UNSUPPORTED: S3M effect 0D is not supported") {
		t.Fatalf("stderr = %q, want M warning", stderr.String())
	}

	dir := t.TempDir()
	input, _ := copyS3MEffectsFixture(t, dir, "strict.s3m")
	output := filepath.Join(dir, "strict.mmp")
	stdout.Reset()
	stderr.Reset()
	code = runConvert([]string{input, "--strict", "--output", output}, &stdout, &stderr)
	if code != 4 {
		t.Fatalf("runConvert(strict) = %d, want 4; stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "W_EFFECT_UNSUPPORTED") ||
		!strings.Contains(stderr.String(), "S3M effect 0D is not supported") {
		t.Fatalf("strict stderr = %q, want warning promoted to error", stderr.String())
	}
	if _, err := os.Stat(output); !os.IsNotExist(err) {
		t.Fatalf("output should not exist on strict failure: %v", err)
	}
}
