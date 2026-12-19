package sequencer

import (
	"math"
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func TestC2Key(t *testing.T) {
	key, detune, clamped := keyFromPeriod(428)
	if key != 57 || math.Abs(detune) > 1e-9 || clamped {
		t.Fatalf("keyFromPeriod(428) = %d/%v/%v, want 57/0/false", key, detune, clamped)
	}
}

func TestC1Key(t *testing.T) {
	key, detune, clamped := keyFromPeriod(856)
	if key != 45 || math.Abs(detune) > 1e-9 || clamped {
		t.Fatalf("keyFromPeriod(856) = %d/%v/%v, want 45/0/false", key, detune, clamped)
	}
}

func TestFractionalDetune(t *testing.T) {
	key, detune, clamped := keyFromPeriod(425)
	if key != 57 {
		t.Fatalf("key = %d, want 57", key)
	}
	if detune <= 0 || detune >= 0.5 || clamped {
		t.Fatalf("detune = %v, want fractional in (0, 0.5)", detune)
	}
}

func TestZeroPeriodUsesPrevious(t *testing.T) {
	project := eventProject()
	state := channelState{index: 0, sample: 1, period: 428}
	event, ok, diagnostics := makeNoteEvent(project, &state, 1, 0, 0, 0, 0)
	if !ok {
		t.Fatalf("makeNoteEvent() ok = false, diagnostics %v", diagnostics)
	}
	if event.Period != 428 || event.Key != 57 {
		t.Fatalf("event = %+v, want period 428 key 57", event)
	}
}

func TestNoteWithoutPeriodWarning(t *testing.T) {
	project := eventProject()
	state := channelState{index: 0, sample: 1}
	_, ok, diagnostics := makeNoteEvent(project, &state, 1, 0, 0, 0, 0)
	if ok || !hasDiagnostic(diagnostics, "W_NOTE_WITHOUT_PERIOD") {
		t.Fatalf("makeNoteEvent() ok=%v diagnostics=%v, want false/W_NOTE_WITHOUT_PERIOD", ok, diagnostics)
	}
}

func TestDetuneClampWarning(t *testing.T) {
	key, detune, clamped := applyDetune(-100)
	if key != 0 || detune != -tracker.MaxDetuning || !clamped {
		t.Fatalf("applyDetune(-100) = %d/%v/%v, want 0/-60/true", key, detune, clamped)
	}
	key, detune, clamped = applyDetune(200)
	if key != 127 || detune != tracker.MaxDetuning || !clamped {
		t.Fatalf("applyDetune(200) = %d/%v/%v, want 127/60/true", key, detune, clamped)
	}
}
