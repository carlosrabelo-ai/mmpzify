package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func convertVolumeFixture(t *testing.T) (string, string, string) {
	t.Helper()
	dir := t.TempDir()
	input := copyFixtureFile(t, dir, "effects_volume.mod", "effects_volume.mod")
	output := filepath.Join(dir, "volume.mmp")
	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{input, "--output", output}, &stdout, &stderr); code != 0 {
		t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("ReadFile(output) error = %v", err)
	}
	return string(data), stdout.String(), stderr.String()
}

func TestVolumeSlideProject(t *testing.T) {
	text, _, stderr := convertVolumeFixture(t)
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	for _, part := range []string{
		`<amp id="1000" value="50" scale_type="linear"/>`,
		`<automationpattern pos="0" len="768" name="amp" prog="0" tens="0" mute="0">`,
		`<time pos="0" value="50"/>`,
		`<time pos="12" value="50"/>`,
		`<time pos="14" value="54.6875"/>`,
		`<time pos="22" value="73.4375"/>`,
		`<note key="57" vol="100" pan="0" len="52" pos="0"/>`,
	} {
		if !strings.Contains(text, part) {
			t.Fatalf("XML missing %q\n%s", part, text)
		}
	}
}

func TestTremoloProject(t *testing.T) {
	text, _, _ := convertVolumeFixture(t)
	for _, part := range []string{
		`<time pos="24" value="73.4375"/>`,
		`<time pos="26" value="82.8125"/>`,
		`<time pos="28" value="90.625"/>`,
		`<time pos="30" value="95.3125"/>`,
		`<time pos="32" value="96.875"/>`,
		`<time pos="34" value="95.3125"/>`,
	} {
		if !strings.Contains(text, part) {
			t.Fatalf("XML missing tremolo point %q\n%s", part, text)
		}
	}
	if !strings.Contains(text, `<track type="5" name="AUTO Channel 1 · amp" solo="0" muted="0">`) {
		t.Fatalf("XML missing AUTO amp track\n%s", text)
	}
}

func TestPanningProject(t *testing.T) {
	text, _, _ := convertVolumeFixture(t)
	for _, part := range []string{
		`<pan id="1001" value="50" scale_type="linear"/>`,
		`<track type="5" name="AUTO Channel 1 · pan" solo="0" muted="0">`,
		`<automationpattern pos="0" len="768" name="pan" prog="0" tens="0" mute="0">`,
		`<time pos="36" value="50"/>`,
	} {
		if !strings.Contains(text, part) {
			t.Fatalf("XML missing pan marker %q\n%s", part, text)
		}
	}
	if !strings.Contains(text, `<note key="57" vol="100" pan="0" len="52" pos="0"/>`) {
		t.Fatalf("note with pan automation must write pan=0\n%s", text)
	}
}

func TestNoteCutProject(t *testing.T) {
	text, _, _ := convertVolumeFixture(t)
	for _, part := range []string{
		`<note key="57" vol="100" pan="0" len="52" pos="0"/>`,
		`<time pos="52" value="0"/>`,
	} {
		if !strings.Contains(text, part) {
			t.Fatalf("XML missing cut marker %q\n%s", part, text)
		}
	}
}
