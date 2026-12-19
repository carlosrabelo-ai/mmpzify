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

func TestEffectDetunePointApplication(t *testing.T) {
	event := tracker.Event{Tick: 12, Key: 57, Detune: 0.25}
	points := []pitchTick{
		{Tick: 0, Period: 428},
		{Tick: 1, Period: 428},
		{Tick: 2, Period: 428},
		{Tick: 5, Period: 856},
	}
	applyPitchPoints(&event, points, 12, 12, 6, 1)
	if len(event.DetunePoints) != 4 {
		t.Fatalf("points = %+v, want 4", event.DetunePoints)
	}
	wantTicks := []int{0, 2, 4, 10}
	wantValues := []float64{0, 0, 0, -12}
	for i := range wantTicks {
		if event.DetunePoints[i].Tick != wantTicks[i] || math.Abs(event.DetunePoints[i].Value-wantValues[i]) > 1e-9 || event.DetunePoints[i].Prog != 1 {
			t.Fatalf("point %d = %+v, want tick %d value %v prog 1", i, event.DetunePoints[i], wantTicks[i], wantValues[i])
		}
	}

	existing := tracker.Event{Tick: 0, Key: 57, Detune: 0.5, DetunePoints: []tracker.DetunePoint{{Tick: 0, Value: 0.5, Prog: 1}}}
	applyPitchPoints(&existing, []pitchTick{{Tick: 0, Period: 428}, {Tick: 1, Period: 428}, {Tick: 2, Period: 428}, {Tick: 3, Period: 428}}, 0, 12, 6, 1)
	if len(existing.DetunePoints) != 4 {
		t.Fatalf("existing points = %+v, want 4", existing.DetunePoints)
	}
	for i, tick := range []int{0, 2, 4, 6} {
		if existing.DetunePoints[i].Tick != tick || existing.DetunePoints[i].Value != 0 {
			t.Fatalf("existing point %d = %+v, want tick %d value 0", i, existing.DetunePoints[i], tick)
		}
	}

	skipped := tracker.Event{Tick: 17, Key: 57, Detune: 0.1}
	applyPitchPoints(&skipped, []pitchTick{
		{Tick: 0, Period: 856}, {Tick: 1, Period: 856}, {Tick: 2, Period: 856},
		{Tick: 3, Period: 856}, {Tick: 4, Period: 856}, {Tick: 5, Period: 856},
	}, 12, 12, 6, 1)
	if len(skipped.DetunePoints) != 4 {
		t.Fatalf("skipped points = %+v, want base + 3 positive relative points", skipped.DetunePoints)
	}
	if skipped.DetunePoints[0].Tick != 0 || skipped.DetunePoints[0].Value != 0.1 || skipped.DetunePoints[0].Prog != 1 {
		t.Fatalf("base point = %+v, want tick 0 value 0.1 prog 1", skipped.DetunePoints[0])
	}
	for i, tick := range []int{1, 3, 5} {
		if skipped.DetunePoints[i+1].Tick != tick {
			t.Fatalf("skipped point %d = %+v, want tick %d", i, skipped.DetunePoints[i+1], tick)
		}
	}

	if got := detuneForPeriod(856, 57); math.Abs(got+12) > 1e-9 {
		t.Fatalf("detuneForPeriod(856,57) = %v, want -12", got)
	}
	if got := detuneForPeriod(428, 57); math.Abs(got) > 1e-9 {
		t.Fatalf("detuneForPeriod(428,57) = %v, want 0", got)
	}

	merge := tracker.Event{Tick: 0, DetunePoints: []tracker.DetunePoint{{Tick: 0, Value: 1, Prog: 1}}}
	appendDetunePoint(&merge, tracker.DetunePoint{Tick: 0, Value: 2, Prog: 0})
	if len(merge.DetunePoints) != 1 || merge.DetunePoints[0].Value != 2 || merge.DetunePoints[0].Prog != 0 {
		t.Fatalf("merged points = %+v, want single replacement point", merge.DetunePoints)
	}
}
