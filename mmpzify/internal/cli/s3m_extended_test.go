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

func s3mExtendedFixturePath() string {
	return filepath.Join("..", "..", "..", "testdata", "s3m", "stereo16.s3m")
}

func copyS3MExtendedFixture(t *testing.T, dir, name string) (string, []byte) {
	t.Helper()
	data, err := os.ReadFile(s3mExtendedFixturePath())
	if err != nil {
		t.Fatalf("ReadFile(fixture) error = %v", err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	return path, data
}

func TestInspectS3M16Stereo(t *testing.T) {
	path := s3mExtendedFixturePath()
	var stdout, stderr bytes.Buffer
	code := runInspect([]string{path}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("runInspect() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	out := stdout.String()
	for _, want := range []string{
		"format: s3m\n",
		"magic: SCRM channels: 2\n",
		"samples: 2\n",
		`  S01 name="mono16" length=16 volume=64 finetune=0 loop=4+8 sha256=3bc3d8d6ccda5257b13186e75ef155ce70ca8ade9dddd4bbd983f69fd98bf718` + "\n",
		`  S02 name="stereo8" length=16 volume=64 finetune=0 loop=2+4 sha256=fa25432be879ef7c8c39ab69230efaec143b5e1cd1f22e9e94ae7fb9a8895188` + "\n",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("stdout =\n%s\nmissing %q", out, want)
		}
	}
}

func TestPlanS3MInitialPan(t *testing.T) {
	path := s3mExtendedFixturePath()
	var stdout, stderr bytes.Buffer
	code := runPlan([]string{path, "--json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("runPlan() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	var result planJSON
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		t.Fatalf("Unmarshal() error = %v; stdout = %q", err, stdout.String())
	}
	if len(result.Channels) != 2 {
		t.Fatalf("channels = %+v, want 2", result.Channels)
	}
	if len(result.Channels[0].Items) == 0 || result.Channels[0].Items[0].Kind != "NOTE_ON" || result.Channels[0].Items[0].Pan != -100 {
		t.Fatalf("channel 0 items = %+v, want note pan -100", result.Channels[0].Items)
	}
	if len(result.Channels[1].Items) == 0 || result.Channels[1].Items[0].Kind != "NOTE_ON" || result.Channels[1].Items[0].Pan != 100 {
		t.Fatalf("channel 1 items = %+v, want note pan 100", result.Channels[1].Items)
	}
}

func TestConvertS3M16StereoWAV(t *testing.T) {
	dir := t.TempDir()
	input, _ := copyS3MExtendedFixture(t, dir, "stereo16.s3m")
	var stdout, stderr bytes.Buffer
	code := runConvert([]string{input}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	folder := filepath.Join(dir, "stereo16")

	mono, err := os.ReadFile(filepath.Join(folder, "stereo16_S01.wav"))
	if err != nil {
		t.Fatalf("ReadFile(S01) error = %v", err)
	}
	if channels := binary.LittleEndian.Uint16(mono[22:24]); channels != 1 {
		t.Fatalf("S01 channels = %d, want 1", channels)
	}
	if bits := binary.LittleEndian.Uint16(mono[34:36]); bits != 16 {
		t.Fatalf("S01 bits = %d, want 16", bits)
	}
	if rate := binary.LittleEndian.Uint32(mono[24:28]); rate != 8287 {
		t.Fatalf("S01 rate = %d, want 8287", rate)
	}
	if dataSize := binary.LittleEndian.Uint32(mono[40:44]); dataSize != 12 {
		t.Fatalf("S01 data size = %d, want 12 (loop end trimmed)", dataSize)
	}
	if !bytes.Equal(mono[44:48], []byte{0x00, 0x80, 0x00, 0xC0}) {
		t.Fatalf("S01 first samples = %x, want 008000c0", mono[44:48])
	}

	stereo, err := os.ReadFile(filepath.Join(folder, "stereo16_S02.wav"))
	if err != nil {
		t.Fatalf("ReadFile(S02) error = %v", err)
	}
	if channels := binary.LittleEndian.Uint16(stereo[22:24]); channels != 2 {
		t.Fatalf("S02 channels = %d, want 2", channels)
	}
	if bits := binary.LittleEndian.Uint16(stereo[34:36]); bits != 16 {
		t.Fatalf("S02 bits = %d, want 16", bits)
	}
	if dataSize := binary.LittleEndian.Uint32(stereo[40:44]); dataSize != 24 {
		t.Fatalf("S02 data size = %d, want 24 (loop end trimmed)", dataSize)
	}
	if !bytes.Equal(stereo[44:48], []byte{0x00, 0x80, 0x00, 0x00}) {
		t.Fatalf("S02 first frame = %x, want 00800000", stereo[44:48])
	}
}

func TestConvertS3MInitialPan(t *testing.T) {
	dir := t.TempDir()
	input, _ := copyS3MExtendedFixture(t, dir, "stereo16.s3m")
	var stdout, stderr bytes.Buffer
	code := runConvert([]string{input}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	xmlPath := filepath.Join(dir, "stereo16", "stereo16.mmp")
	xml, err := os.ReadFile(xmlPath)
	if err != nil {
		t.Fatalf("ReadFile(mmp) error = %v", err)
	}
	text := string(xml)
	for _, want := range []string{
		`<note key="57" vol="100" pan="-100" len="768" pos="0"/>`,
		`<note key="57" vol="100" pan="100" len="768" pos="0"/>`,
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("XML missing %q\n%s", want, text)
		}
	}
}

func TestS3MUnsupportedPackStillFails(t *testing.T) {
	dir := t.TempDir()
	input, data := copyS3MExtendedFixture(t, dir, "packed.s3m")
	data[0x70+0x1E] = 1
	if err := os.WriteFile(input, data, 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	var stdout, stderr bytes.Buffer
	code := runConvert([]string{input}, &stdout, &stderr)
	if code != 4 {
		t.Fatalf("runConvert() = %d, want 4; stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "E_UNSUPPORTED_S3M_SAMPLE") {
		t.Fatalf("stderr = %q, want E_UNSUPPORTED_S3M_SAMPLE", stderr.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "packed")); !os.IsNotExist(err) {
		t.Fatalf("output folder should not exist on parse failure: %v", err)
	}
}
