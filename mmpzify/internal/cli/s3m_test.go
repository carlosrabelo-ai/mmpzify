package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func s3mFixturePath() string {
	return filepath.Join("..", "..", "..", "testdata", "s3m", "one_sample.s3m")
}

func TestInspectS3MFixture(t *testing.T) {
	path := s3mFixturePath()
	var stdout, stderr bytes.Buffer
	code := runInspect([]string{path}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("runInspect() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	want := "mmpzify inspect: " + path + "\n" +
		"format: s3m\n" +
		"title: One Sample S3M\n" +
		"magic: SCRM channels: 2\n" +
		"song_length: 1 restart: 0\n" +
		"orders: 0\n" +
		"patterns: 1\n" +
		"samples: 1\n"
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	pcm := append([]byte(nil), data[0x200:0x200+512]...)
	for i := range pcm {
		pcm[i] ^= 0x80
	}
	sum := sha256.Sum256(pcm)
	want += fmt.Sprintf("  S01 name=\"bass\" length=512 volume=64 finetune=0 loop=64+128 sha256=%s\n", hex.EncodeToString(sum[:]))
	if stdout.String() != want {
		t.Fatalf("stdout =\n%s\nwant =\n%s", stdout.String(), want)
	}
}

func TestInspectS3MJSON(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := runInspect([]string{s3mFixturePath(), "--json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("runInspect() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	const want = `{"ok":true,"format":"s3m","title":"One Sample S3M","magic":"SCRM","channels":2,"song_length":1,"restart":0,"orders":[0],"patterns":1,"samples":1}` + "\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestPlanS3MFixture(t *testing.T) {
	path := s3mFixturePath()
	var stdout, stderr bytes.Buffer
	code := runPlan([]string{path}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("runPlan() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	want := "mmpzify plan: " + path + "\n" +
		"format: s3m\n" +
		"rows: 64 ticks: 768 bars: 4\n" +
		"tempo:\n" +
		"  tick 0 bpm 125 speed 6 bpm_lmms 125.0\n" +
		"channels:\n" +
		"  CH1 events 2 notes 1\n" +
		"    tick 0 SET_VOLUME value=32\n" +
		"    tick 0 NOTE_ON sample=1 period=428 duration=768\n" +
		"  CH2 events 0 notes 0\n"
	if stdout.String() != want {
		t.Fatalf("stdout =\n%s\nwant =\n%s", stdout.String(), want)
	}
}

func TestInspectS3MMisnamedMod(t *testing.T) {
	data, err := os.ReadFile(s3mFixturePath())
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	path := filepath.Join(t.TempDir(), "djdancer.mod")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	var stdout, stderr bytes.Buffer
	code := runInspect([]string{path}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("runInspect() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if !bytes.Contains(stdout.Bytes(), []byte("format: s3m\n")) {
		t.Fatalf("stdout = %q, want format s3m", stdout.String())
	}
}

func copyS3MFixture(t *testing.T, dir, name string) (string, []byte) {
	t.Helper()
	data, err := os.ReadFile(s3mFixturePath())
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	return path, data
}

func TestConvertS3MFixture(t *testing.T) {
	dir := t.TempDir()
	input, _ := copyS3MFixture(t, dir, "song.s3m")
	var stdout, stderr bytes.Buffer
	code := runConvert([]string{input}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	folder := filepath.Join(dir, "song")
	output := filepath.Join(folder, "song.mmp")
	info, err := os.Stat(output)
	if err != nil {
		t.Fatalf("Stat(output) error = %v", err)
	}
	want := "convert: wrote " + output + " (" + itoaTest(int(info.Size())) + " bytes, schema 1.2)\n" +
		"instruments: 1 external -> " + folder + "\n" +
		"instrument tracks: 1\n" +
		"sample variants: 0 (limit 64)\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
	xml, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("ReadFile(output) error = %v", err)
	}
	absWav, err := filepath.Abs(filepath.Join(folder, "song_S01.wav"))
	if err != nil {
		t.Fatalf("Abs() error = %v", err)
	}
	if !strings.Contains(string(xml), `src="`+absWav+`"`) {
		t.Fatalf("XML missing absolute src %q", absWav)
	}
	if !strings.HasPrefix(string(xml), `<?xml version="1.0" encoding="UTF-8"?>`) {
		t.Fatalf("XML header missing: %q", xml[:minTest(len(xml), 60)])
	}
}

func TestConvertS3MWAVs(t *testing.T) {
	dir := t.TempDir()
	input, _ := copyS3MFixture(t, dir, "song.s3m")
	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{input}, &stdout, &stderr); code != 0 {
		t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	wavPath := filepath.Join(dir, "song", "song_S01.wav")
	data, err := os.ReadFile(wavPath)
	if err != nil {
		t.Fatalf("ReadFile(%s) error = %v", wavPath, err)
	}
	if len(data) < 44 || string(data[0:4]) != "RIFF" || string(data[8:12]) != "WAVE" {
		t.Fatalf("not a RIFF/WAVE file: %q", data[:minTest(len(data), 12)])
	}
	if rate := binary.LittleEndian.Uint32(data[24:28]); rate != 8287 {
		t.Fatalf("WAV rate = %d, want 8287", rate)
	}
	if channels := binary.LittleEndian.Uint16(data[22:24]); channels != 1 {
		t.Fatalf("WAV channels = %d, want 1", channels)
	}
	if bits := binary.LittleEndian.Uint16(data[34:36]); bits != 16 {
		t.Fatalf("WAV bits = %d, want 16", bits)
	}
	if dataSize := binary.LittleEndian.Uint32(data[40:44]); dataSize != 192*2 {
		t.Fatalf("WAV data size = %d, want %d (loop end trimmed)", dataSize, 192*2)
	}
}

func TestConvertS3MMisnamedMod(t *testing.T) {
	dir := t.TempDir()
	input, _ := copyS3MFixture(t, dir, "djdancer.mod")
	var stdout, stderr bytes.Buffer
	code := runConvert([]string{input}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "djdancer", "djdancer.mmp")); err != nil {
		t.Fatalf("Stat(s3m output) error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "djdancer", "djdancer_S01.wav")); err != nil {
		t.Fatalf("Stat(s3m WAV) error = %v", err)
	}
	if !strings.Contains(stdout.String(), "convert: wrote "+filepath.Join(dir, "djdancer", "djdancer.mmp")) {
		t.Fatalf("stdout = %q, want s3m output summary", stdout.String())
	}
}

func TestS3MStrictFailure(t *testing.T) {
	dir := t.TempDir()
	input, data := copyS3MFixture(t, dir, "warn.s3m")
	data[0x42] = 16 // unsupported Adlib channel setting warning
	if err := os.WriteFile(input, data, 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{input, "--strict"}, &stdout, &stderr); code != 4 {
		t.Fatalf("runConvert() = %d, want 4; stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "W_UNSUPPORTED_S3M_CHANNEL") {
		t.Fatalf("stderr = %q, want W_UNSUPPORTED_S3M_CHANNEL", stderr.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "warn")); !os.IsNotExist(err) {
		t.Fatalf("output folder should not exist on strict failure: %v", err)
	}
}

func TestS3MUnsupportedSampleExitCode(t *testing.T) {
	dir := t.TempDir()
	input, data := copyS3MFixture(t, dir, "packed.s3m")
	data[0x70+0x1E] = 1
	if err := os.WriteFile(input, data, 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{input}, &stdout, &stderr); code != 4 {
		t.Fatalf("runConvert() = %d, want 4; stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "E_UNSUPPORTED_S3M_SAMPLE") {
		t.Fatalf("stderr = %q, want E_UNSUPPORTED_S3M_SAMPLE", stderr.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "packed")); !os.IsNotExist(err) {
		t.Fatalf("output folder should not exist on parse failure: %v", err)
	}
}

func TestS3MFormatPrecedenceMODWins(t *testing.T) {
	dir := t.TempDir()
	data := readFixture(t)
	copy(data[0x2C:0x30], "SCRM")
	path := filepath.Join(dir, "mod_with_scrm.mod")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	var stdout, stderr bytes.Buffer
	code := runInspect([]string{path}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("runInspect() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if !bytes.Contains(stdout.Bytes(), []byte("format: mod\n")) {
		t.Fatalf("stdout = %q, want format mod precedence", stdout.String())
	}
}

func TestS3MHelpStillMODNeutral(t *testing.T) {
	help := HelpText()
	if !strings.Contains(help, "  convert <file>...    Convert one or more MOD files to .mmp\n") {
		t.Fatalf("HelpText() = %q, want existing convert line", help)
	}
}
