package wav

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func TestRIFFHeader(t *testing.T) {
	sample := tracker.Sample{PCM: []byte{0}, BitDepth: 8, Channels: 1, Rate: 8000}
	data, err := Encode(sample, 0)
	if err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	if string(data[0:4]) != "RIFF" || string(data[8:12]) != "WAVE" || string(data[12:16]) != "fmt " || string(data[36:40]) != "data" {
		t.Fatalf("bad RIFF chunks: %q %q %q %q", data[0:4], data[8:12], data[12:16], data[36:40])
	}
	if got, want := binary.LittleEndian.Uint32(data[4:8]), uint32(len(data)-8); got != want {
		t.Fatalf("RIFF size = %d, want %d", got, want)
	}
	if got, want := binary.LittleEndian.Uint16(data[20:22]), uint16(1); got != want {
		t.Fatalf("format = %d, want %d", got, want)
	}
	if got, want := binary.LittleEndian.Uint16(data[22:24]), uint16(1); got != want {
		t.Fatalf("channels = %d, want %d", got, want)
	}
	if got, want := binary.LittleEndian.Uint32(data[24:28]), uint32(8000); got != want {
		t.Fatalf("rate = %d, want %d", got, want)
	}
	if got, want := binary.LittleEndian.Uint16(data[34:36]), uint16(16); got != want {
		t.Fatalf("bits = %d, want %d", got, want)
	}
	if got, want := binary.LittleEndian.Uint32(data[40:44]), uint32(2); got != want {
		t.Fatalf("data size = %d, want %d", got, want)
	}
}

func TestPCM8To16(t *testing.T) {
	sample := tracker.Sample{PCM: []byte{0x00, 0x7F, 0x80, 0xFF}, BitDepth: 8, Channels: 1, Rate: 8000}
	data, err := Encode(sample, 0)
	if err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	want := []int16{0, 127 << 8, -128 << 8, -1 << 8}
	for i, expected := range want {
		got := int16(binary.LittleEndian.Uint16(data[44+i*2:]))
		if got != expected {
			t.Fatalf("sample %d = %d, want %d", i, got, expected)
		}
	}
}

func TestStereoLayout(t *testing.T) {
	sample := tracker.Sample{
		PCM:      []byte{0x01, 0x00, 0x02, 0x00, 0x03, 0x00, 0x04, 0x00},
		BitDepth: 16, Channels: 2, Rate: 44100,
	}
	data, err := Encode(sample, 0)
	if err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	want := []int16{1, 2, 3, 4}
	for i, expected := range want {
		got := int16(binary.LittleEndian.Uint16(data[44+i*2:]))
		if got != expected {
			t.Fatalf("sample %d = %d, want %d", i, got, expected)
		}
	}
	if got, want := binary.LittleEndian.Uint16(data[22:24]), uint16(2); got != want {
		t.Fatalf("channels = %d, want %d", got, want)
	}
}

func TestRateOverride(t *testing.T) {
	sample := tracker.Sample{PCM: []byte{0}, BitDepth: 8, Channels: 1, Rate: 8000}
	data, err := Encode(sample, 22050)
	if err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	if got, want := binary.LittleEndian.Uint32(data[24:28]), uint32(22050); got != want {
		t.Fatalf("rate = %d, want %d", got, want)
	}
	if got, want := binary.LittleEndian.Uint32(data[28:32]), uint32(22050*2); got != want {
		t.Fatalf("byte rate = %d, want %d", got, want)
	}
}

func TestWAVUnsupportedInput(t *testing.T) {
	tests := []struct {
		name   string
		sample tracker.Sample
	}{
		{name: "bit depth", sample: tracker.Sample{BitDepth: 12, Channels: 1}},
		{name: "channels", sample: tracker.Sample{BitDepth: 8, Channels: 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Encode(tt.sample, 0); err == nil {
				t.Fatal("Encode() error = nil, want error")
			}
		})
	}
}

func TestWriteFile(t *testing.T) {
	sample := tracker.Sample{PCM: []byte{0x00, 0x7F}, BitDepth: 8, Channels: 1, Rate: 8000}
	path := filepath.Join(t.TempDir(), "sample.wav")
	if err := Write(path, sample, 0); err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	want, err := Encode(sample, 0)
	if err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	if !bytes.Equal(data, want) {
		t.Fatalf("written bytes differ from Encode()")
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat() error = %v", err)
	}
	if info.Mode().Perm() != 0o644 {
		t.Fatalf("mode = %o, want 644", info.Mode().Perm())
	}
}
