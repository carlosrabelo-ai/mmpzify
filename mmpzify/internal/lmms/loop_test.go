package lmms

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func TestLFrameSchema12(t *testing.T) {
	sample := tracker.Sample{
		PCM: []byte{0, 1, 2, 3}, BitDepth: 8, Channels: 1,
		LoopStart: 1, LoopLength: 3, LoopEnabled: true,
	}
	looped, lframe := loopParameters(trimToLoop(sample), Schema12)
	if looped != 1 {
		t.Fatalf("looped = %d, want 1", looped)
	}
	if math.Abs(lframe-1.0/3.0) > 1e-6 {
		t.Fatalf("lframe = %v, want %v", lframe, 1.0/3.0)
	}

	sample.LoopStart = 4
	_, lframe = loopParameters(trimToLoop(sample), Schema12)
	if lframe != 0.999999 {
		t.Fatalf("lframe at frames = %v, want 0.999999", lframe)
	}
}

func TestLFrameFormatting(t *testing.T) {
	tests := []struct {
		name   string
		value  float64
		output string
	}{
		{name: "one third", value: 1.0 / 3.0, output: "0.333333"},
		{name: "half", value: 0.5, output: "0.5"},
		{name: "zero", value: 0, output: "0"},
		{name: "edge", value: 0.999999, output: "0.999999"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "lframe.xml")
			writer, err := NewWriter(path, 0)
			if err != nil {
				t.Fatalf("NewWriter() error = %v", err)
			}
			if err := writer.OpenTag("t"); err != nil {
				t.Fatalf("OpenTag() error = %v", err)
			}
			if err := writer.AttrFloat("lframe", tt.value, 6); err != nil {
				t.Fatalf("AttrFloat() error = %v", err)
			}
			if err := writer.CloseTag(); err != nil {
				t.Fatalf("CloseTag() error = %v", err)
			}
			if err := writer.Close(); err != nil {
				t.Fatalf("Close() error = %v", err)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("ReadFile() error = %v", err)
			}
			want := `<t lframe="` + tt.output + `"/>`
			if string(data) != want {
				t.Fatalf("output = %q, want %q", data, want)
			}
		})
	}
}

func TestTrimToLoopEnd(t *testing.T) {
	sample := tracker.Sample{
		PCM: []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, BitDepth: 8, Channels: 1,
		LoopStart: 2, LoopLength: 3, LoopEnabled: true,
	}
	trimmed := trimToLoop(sample)
	if len(trimmed.PCM) != 5 {
		t.Fatalf("trimmed PCM length = %d, want 5", len(trimmed.PCM))
	}
	if len(sample.PCM) != 10 {
		t.Fatalf("source PCM was mutated: %d", len(sample.PCM))
	}

	stereo := tracker.Sample{
		PCM:      []byte{0, 0, 1, 0, 2, 0, 3, 0, 4, 0, 5, 0, 6, 0, 7, 0},
		BitDepth: 16, Channels: 2,
		LoopStart: 1, LoopLength: 2, LoopEnabled: true,
	}
	if got := len(trimToLoop(stereo).PCM); got != 12 {
		t.Fatalf("stereo trimmed length = %d, want 12", got)
	}
}

func TestLoopEdgeCases(t *testing.T) {
	t.Run("disabled loop", func(t *testing.T) {
		sample := tracker.Sample{PCM: []byte{1, 2}, BitDepth: 8, Channels: 1}
		looped, lframe := loopParameters(sample)
		if looped != 0 || lframe != 0 {
			t.Fatalf("loopParameters() = %d, %v, want 0, 0", looped, lframe)
		}
	})

	t.Run("empty PCM", func(t *testing.T) {
		sample := tracker.Sample{BitDepth: 8, Channels: 1, LoopEnabled: true}
		looped, lframe := loopParameters(sample)
		if looped != 0 || lframe != 0 {
			t.Fatalf("loopParameters() = %d, %v, want 0, 0", looped, lframe)
		}
	})

	t.Run("loop start zero", func(t *testing.T) {
		sample := tracker.Sample{
			PCM: []byte{0, 1, 2, 3}, BitDepth: 8, Channels: 1,
			LoopStart: 0, LoopLength: 4, LoopEnabled: true,
		}
		looped, lframe := loopParameters(sample)
		if looped != 1 || lframe != 0 {
			t.Fatalf("loopParameters() = %d, %v, want 1, 0", looped, lframe)
		}
	})

	t.Run("invalid frame bytes", func(t *testing.T) {
		sample := tracker.Sample{PCM: []byte{1, 2}, BitDepth: 0, Channels: 0, LoopEnabled: true}
		looped, lframe := loopParameters(sample)
		if looped != 0 || lframe != 0 {
			t.Fatalf("loopParameters() = %d, %v, want 0, 0", looped, lframe)
		}
	})
}
