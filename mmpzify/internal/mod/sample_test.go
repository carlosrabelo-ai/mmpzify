package mod

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func TestSequentialOffsets(t *testing.T) {
	samples := make([]tracker.Sample, 32)
	samples[1].Length = 2
	samples[2].Length = 3

	start := sampleDataStart(1, 4)
	data := make([]byte, start+5)
	copy(data[start:], []byte{1, 2, 3, 4, 5})

	diagnostics, err := extractSamples(data, 1, 4, samples, false)
	if err != nil {
		t.Fatalf("extractSamples() error = %v", err)
	}
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %v, want none", diagnostics)
	}
	if got, want := samples[1].PCM, []byte{1, 2}; !bytes.Equal(got, want) {
		t.Fatalf("sample 1 PCM = %v, want %v", got, want)
	}
	if got, want := samples[2].PCM, []byte{3, 4, 5}; !bytes.Equal(got, want) {
		t.Fatalf("sample 2 PCM = %v, want %v", got, want)
	}
}

func TestTruncatedSampleZeroPads(t *testing.T) {
	samples := make([]tracker.Sample, 32)
	samples[1].Length = 4

	start := sampleDataStart(1, 4)
	data := make([]byte, start+2)
	copy(data[start:], []byte{0xAA, 0xBB})

	diagnostics, err := extractSamples(data, 1, 4, samples, false)
	if err != nil {
		t.Fatalf("extractSamples() error = %v", err)
	}
	if got, want := samples[1].PCM, []byte{0xAA, 0xBB, 0x00, 0x00}; !bytes.Equal(got, want) {
		t.Fatalf("sample PCM = %v, want %v", got, want)
	}
	if !hasDiagnostic(diagnostics, "W_SAMPLE_TRUNCATED") {
		t.Fatalf("diagnostics = %v, want W_SAMPLE_TRUNCATED", diagnostics)
	}
}

func TestTruncatedSampleStrict(t *testing.T) {
	samples := make([]tracker.Sample, 32)
	samples[1].Length = 4

	start := sampleDataStart(1, 4)
	data := make([]byte, start+2)
	copy(data[start:], []byte{0xAA, 0xBB})

	diagnostics, err := extractSamples(data, 1, 4, samples, true)
	if err == nil {
		t.Fatal("extractSamples() error = nil, want error")
	}
	diagnostic, ok := findDiagnostic(diagnostics, "E_TRUNCATED_SAMPLES")
	if !ok {
		t.Fatalf("diagnostics = %v, want E_TRUNCATED_SAMPLES", diagnostics)
	}
	if diagnostic.Severity != diag.Error {
		t.Fatalf("severity = %v, want Error", diagnostic.Severity)
	}
}

func TestLoopClamp(t *testing.T) {
	start, length, enabled, diagnostics := clampLoop(4, 0, 4, sampleHeaderBase, 1)
	if start != 0 {
		t.Fatalf("loop start = %d, want 0", start)
	}
	if length != 4 {
		t.Fatalf("loop length = %d, want 4", length)
	}
	if !enabled {
		t.Fatal("loop enabled = false, want true")
	}
	diagnostic, ok := findDiagnostic(diagnostics, "W_LOOP_CLAMPED")
	if !ok {
		t.Fatalf("diagnostics = %v, want W_LOOP_CLAMPED", diagnostics)
	}
	if diagnostic.Severity != diag.Warning {
		t.Fatalf("severity = %v, want Warning", diagnostic.Severity)
	}
}

func TestUnusedBytesWarning(t *testing.T) {
	samples := make([]tracker.Sample, 32)
	samples[1].Length = 2

	start := sampleDataStart(1, 4)
	data := make([]byte, start+3)
	copy(data[start:], []byte{1, 2, 3})

	diagnostics, err := extractSamples(data, 1, 4, samples, false)
	if err != nil {
		t.Fatalf("extractSamples() error = %v", err)
	}
	if got, want := samples[1].PCM, []byte{1, 2}; !bytes.Equal(got, want) {
		t.Fatalf("sample PCM = %v, want %v", got, want)
	}
	if !hasDiagnostic(diagnostics, "W_UNUSED_BYTES") {
		t.Fatalf("diagnostics = %v, want W_UNUSED_BYTES", diagnostics)
	}
}

func TestSampleSHA256(t *testing.T) {
	samples := make([]tracker.Sample, 32)
	samples[1].Length = 3

	start := sampleDataStart(1, 4)
	data := make([]byte, start+3)
	copy(data[start:], []byte{9, 8, 7})

	_, err := extractSamples(data, 1, 4, samples, false)
	if err != nil {
		t.Fatalf("extractSamples() error = %v", err)
	}
	sum := sha256.Sum256([]byte{9, 8, 7})
	if got, want := samples[1].SHA256, hex.EncodeToString(sum[:]); got != want {
		t.Fatalf("SHA-256 = %q, want %q", got, want)
	}
}
