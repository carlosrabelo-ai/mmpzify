package cli

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func convert15Fixture(t *testing.T) (string, string, string, string) {
	t.Helper()
	dir := t.TempDir()
	input := copyFixtureFile(t, dir, "fifteen_sample.mod", "fifteen_sample.mod")
	output := filepath.Join(dir, "fifteen.mmp")
	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{input, "--output", output}, &stdout, &stderr); code != 0 {
		t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("ReadFile(output) error = %v", err)
	}
	return string(data), stdout.String(), stderr.String(), filepath.Join(dir, "fifteen.samples")
}

func TestInspect15Sample(t *testing.T) {
	dir := t.TempDir()
	input := copyFixtureFile(t, dir, "fifteen_sample.mod", "fifteen_sample.mod")
	var stdout, stderr bytes.Buffer
	if code := runInspect([]string{input}, &stdout, &stderr); code != 0 {
		t.Fatalf("runInspect() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	text := stdout.String()
	for _, part := range []string{
		"format: mod\n",
		"title: Fifteen Sample\n",
		"magic: (none) channels: 4\n",
		"song_length: 2 restart: 0\n",
		"orders: 0 1\n",
		"patterns: 2\n",
		"samples: 15\n",
		`  S01 name="lead" length=16 volume=64 finetune=0 loop=0+16 sha256=be45cb2605bf36bebde684841a28f0fd43c69850a3dce5fedba69928ee3a8991`,
		`  S15 name="last" length=4 volume=48 finetune=1 loop=0+2 sha256=5d80a94e0676adf68a902792eff9ba65d04d5e66c67449add580689a57b34c80`,
	} {
		if !strings.Contains(text, part) {
			t.Fatalf("stdout missing %q\n%s", part, text)
		}
	}
	if strings.Contains(text, "S16 ") {
		t.Fatalf("stdout unexpectedly lists S16\n%s", text)
	}
	if got := strings.Count(text, "  S"); got != 15 {
		t.Fatalf("sample lines = %d, want 15", got)
	}
}

func TestInspect15SampleJSON(t *testing.T) {
	dir := t.TempDir()
	input := copyFixtureFile(t, dir, "fifteen_sample.mod", "fifteen_sample.mod")
	var stdout, stderr bytes.Buffer
	if code := runInspect([]string{input, "--json"}, &stdout, &stderr); code != 0 {
		t.Fatalf("runInspect() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	var result inspectResult
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if !result.OK || result.Format != "mod" || result.Title != "Fifteen Sample" || result.Magic != "" ||
		result.Channels != 4 || result.SongLength != 2 || result.Restart != 0 ||
		result.Patterns != 2 || result.Samples != 15 {
		t.Fatalf("inspect result = %+v", result)
	}
	if len(result.Orders) != 2 || result.Orders[0] != 0 || result.Orders[1] != 1 {
		t.Fatalf("orders = %v, want [0 1]", result.Orders)
	}
	if !strings.Contains(stdout.String(), `"magic":""`) {
		t.Fatalf("JSON magic should be empty: %s", stdout.String())
	}
}

func TestPlan15Sample(t *testing.T) {
	dir := t.TempDir()
	input := copyFixtureFile(t, dir, "fifteen_sample.mod", "fifteen_sample.mod")
	var stdout, stderr bytes.Buffer
	if code := runPlan([]string{input, "--json"}, &stdout, &stderr); code != 0 {
		t.Fatalf("runPlan() = %d, want 0; stderr = %q", code, stderr.String())
	}
	var plan planJSON
	if err := json.Unmarshal(stdout.Bytes(), &plan); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if plan.Format != "mod" || plan.Rows != 128 || plan.Ticks != 1536 || plan.Bars != 8 {
		t.Fatalf("plan header = %+v, want mod/128/1536/8", plan)
	}
	if len(plan.Channels) != 4 {
		t.Fatalf("channels = %d, want 4", len(plan.Channels))
	}
	if plan.Channels[0].Index != 1 || plan.Channels[0].Notes != 2 ||
		plan.Channels[1].Index != 2 || plan.Channels[1].Notes != 1 ||
		plan.Channels[2].Notes != 0 || plan.Channels[3].Notes != 0 {
		t.Fatalf("plan channels = %+v", plan.Channels)
	}
	if len(plan.Channels[0].Items) != 2 || plan.Channels[0].Items[0].Sample != 1 ||
		plan.Channels[0].Items[0].Period != 428 || plan.Channels[0].Items[1].Tick != 768 ||
		plan.Channels[0].Items[1].Sample != 15 {
		t.Fatalf("channel 1 items = %+v", plan.Channels[0].Items)
	}
}

func TestConvert15Sample(t *testing.T) {
	text, stdout, stderr, _ := convert15Fixture(t)
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	for _, part := range []string{
		"convert: wrote ",
		" bytes, schema 1.2)\n",
		"instruments: 2 external -> ",
		"instrument tracks: 3\n",
		"sample variants: 0 (limit 64)\n",
	} {
		if !strings.Contains(stdout, part) {
			t.Fatalf("stdout missing %q\n%s", part, stdout)
		}
	}
	for _, part := range []string{
		`<lmms-project creator="mmpzify" creatorversion="1.2.2" version="1.0" type="song">`,
		`<track type="0" name="Channel 1 · S01" solo="0" muted="0">`,
		`<track type="0" name="Channel 1 · S15" solo="0" muted="0">`,
		`<track type="0" name="Channel 2" solo="0" muted="0">`,
		`<note key="57" vol="100" pan="0" len="768" pos="0"/>`,
		`<note key="45" vol="100" pan="0" len="1536" pos="0"/>`,
	} {
		if !strings.Contains(text, part) {
			t.Fatalf("XML missing %q\n%s", part, text)
		}
	}
	if strings.Count(text, `<track type="0"`) != 3 {
		t.Fatalf("instrument tracks = %d, want 3", strings.Count(text, `<track type="0"`))
	}
}

func TestConvert15SampleWAVs(t *testing.T) {
	text, _, _, sampleDir := convert15Fixture(t)
	for _, name := range []string{"fifteen_sample_S01.wav", "fifteen_sample_S15.wav"} {
		path := filepath.Join(sampleDir, name)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("ReadFile(%s) error = %v", path, err)
		}
		if len(data) < 44 || string(data[0:4]) != "RIFF" || string(data[8:12]) != "WAVE" {
			t.Fatalf("%s not a RIFF/WAVE file", name)
		}
		if rate := binary.LittleEndian.Uint32(data[24:28]); rate != 8287 {
			t.Fatalf("%s rate = %d, want 8287", name, rate)
		}
		abs, err := filepath.Abs(path)
		if err != nil {
			t.Fatalf("Abs() error = %v", err)
		}
		if !strings.Contains(text, `src="`+abs+`"`) {
			t.Fatalf("XML missing absolute src %q", abs)
		}
	}
	if _, err := os.Stat(filepath.Join(sampleDir, "fifteen_sample_S02.wav")); !os.IsNotExist(err) {
		t.Fatalf("empty S02 WAV should not exist: %v", err)
	}
}
