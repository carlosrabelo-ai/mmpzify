package sequencer

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"math"
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func TestE0xFilterStateAtNote(t *testing.T) {
	state := unsupportedProject()
	if _, diagnostics := dispatchPitch(state, 0xE, 0x00, 6, 0, 0, 0, 0); len(diagnostics) != 0 || !state.filterEnabled {
		t.Fatalf("E00 filter state=%v diagnostics=%+v, want true/none", state.filterEnabled, diagnostics)
	}
	if _, diagnostics := dispatchPitch(state, 0xE, 0x01, 6, 0, 0, 0, 0); len(diagnostics) != 0 || state.filterEnabled {
		t.Fatalf("E01 filter state=%v diagnostics=%+v, want false/none", state.filterEnabled, diagnostics)
	}

	project := eventProject()
	project.Samples[1].PCM = []byte{0, 64}
	project.Samples[1].Length = 2
	project.Samples[1].Rate = 8287
	project.Samples[1].BitDepth = 8
	project.Samples[1].Channels = 1
	project.Patterns[0].Cells[0] = tracker.Cell{Effect: 0xE, Param: 0x00}
	project.Patterns[0].Cells[1] = tracker.Cell{Note: 428, Instrument: 1}
	project.Patterns[0].Cells[2] = tracker.Cell{Effect: 0xE, Param: 0x01}
	project.Patterns[0].Cells[3] = tracker.Cell{Note: 428, Instrument: 1}

	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %+v, want no error", diagnostics)
	}
	events := plan.Channels[0].Events
	if len(events) != 2 || events[0].Kind != tracker.EventNoteOn || events[1].Kind != tracker.EventNoteOn {
		t.Fatalf("events = %+v, want two notes", events)
	}
	if !events[0].Filtered || events[1].Filtered {
		t.Fatalf("note filtered states = %v/%v, want true/false", events[0].Filtered, events[1].Filtered)
	}
	if len(plan.Variants) != 1 || !plan.Variants[0].Filtered || plan.Variants[0].Channel != 0 ||
		plan.Variants[0].Sample != 1 || plan.Variants[0].Offset != 0 || plan.Variants[0].Mutation != 0 {
		t.Fatalf("variants = %+v, want one filtered variant", plan.Variants)
	}
	if len(plan.UsedPairs) != 2 || plan.UsedPairs[0].Filtered || !plan.UsedPairs[1].Filtered {
		t.Fatalf("used pairs = %+v, want unfiltered then filtered pairs", plan.UsedPairs)
	}
}

func TestFilterLowPassDeterministic(t *testing.T) {
	input := tracker.Sample{
		Index: 1, Name: "src", Length: 4,
		PCM:      []byte{0, 64, 192, 127},
		BitDepth: 8, Channels: 1, Rate: 8287, Volume: 64,
	}
	original := append([]byte(nil), input.PCM...)
	first := filterSample(input)
	second := filterSample(input)
	if !bytes.Equal(first.PCM, second.PCM) || first.SHA256 != second.SHA256 {
		t.Fatalf("filterSample is not deterministic: %v/%q vs %v/%q", first.PCM, first.SHA256, second.PCM, second.SHA256)
	}
	if !bytes.Equal(input.PCM, original) {
		t.Fatal("filterSample mutated input PCM")
	}
	alpha := 1 - math.Exp(-2*math.Pi*3275/8287.0)
	prev := 0.0
	want := make([]byte, len(original))
	for i, raw := range original {
		x := float64(int8(raw)) / 127.0
		y := prev + alpha*(x-prev)
		prev = y
		value := int(math.Round(y * 127.0))
		if value > 127 {
			value = 127
		}
		if value < -128 {
			value = -128
		}
		want[i] = byte(int8(value))
	}
	if !bytes.Equal(first.PCM, want) {
		t.Fatalf("filtered PCM = %v, want %v", first.PCM, want)
	}
	sum := sha256.Sum256(first.PCM)
	if first.SHA256 != hex.EncodeToString(sum[:]) {
		t.Fatalf("filtered SHA = %q, want %q", first.SHA256, hex.EncodeToString(sum[:]))
	}
}

func TestFilterPreservesLoopAndLength(t *testing.T) {
	input := tracker.Sample{
		Index: 1, Name: "bass", Length: 4,
		PCM:      []byte{0, 32, 64, 96},
		BitDepth: 8, Channels: 1, Rate: 8287, Volume: 50, Pan: 20, Finetune: 3,
		LoopStart: 1, LoopLength: 2, LoopEnabled: true, SHA256: "original",
	}
	out := filterSample(input)
	if out.Length != len(out.PCM) || out.Length != 4 || len(out.PCM) != 4 {
		t.Fatalf("length = %d PCM=%d, want 4/4", out.Length, len(out.PCM))
	}
	if out.BitDepth != 8 || out.Channels != 1 || out.Rate != 8287 || out.Volume != 50 ||
		out.Pan != 20 || out.Finetune != 3 || out.LoopStart != 1 || out.LoopLength != 2 || !out.LoopEnabled {
		t.Fatalf("filtered sample lost metadata: %+v", out)
	}
	if out.Name != "bass" || out.SHA256 == "original" || bytes.Equal(out.PCM, input.PCM) {
		t.Fatalf("filtered sample fields = %+v", out)
	}

	stereo16 := tracker.Sample{
		Index: 2, Name: "stereo16", Length: 8,
		PCM:      []byte{0, 0, 0, 0, 0, 0, 0, 0},
		BitDepth: 16, Channels: 2, Rate: 8287, Volume: 64,
		LoopStart: 1, LoopLength: 1, LoopEnabled: true,
	}
	for i := 0; i < 4; i++ {
		binary.LittleEndian.PutUint16(stereo16.PCM[i*2:], uint16(int16(1000*(i+1))))
	}
	filtered16 := filterSample(stereo16)
	if filtered16.Length != 8 || filtered16.BitDepth != 16 || filtered16.Channels != 2 ||
		filtered16.LoopStart != 1 || filtered16.LoopLength != 1 || !filtered16.LoopEnabled {
		t.Fatalf("stereo16 metadata = %+v", filtered16)
	}
	if bytes.Equal(filtered16.PCM, stereo16.PCM) {
		t.Fatal("stereo16 PCM was not filtered")
	}
}
