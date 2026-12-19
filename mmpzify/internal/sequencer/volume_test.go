package sequencer

import (
	"math"
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func TestCxxClampWarning(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Effect: 0xC, Param: 0x50}
	plan, diagnostics := Build(project, Options{})
	if !hasDiagnostic(diagnostics, "W_VOLUME_CLAMPED") {
		t.Fatalf("diagnostics = %v, want W_VOLUME_CLAMPED", diagnostics)
	}
	events := plan.Channels[0].Events
	if len(events) != 1 || events[0].Kind != tracker.EventSetVolume || events[0].Volume != 64 {
		t.Fatalf("events = %+v, want EventSetVolume with volume 64", events)
	}
}

func TestCxxUpdatesDefaultVolume(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Effect: 0xC, Param: 0x20}
	project.Patterns[0].Cells[1] = tracker.Cell{Note: 428, Instrument: 1}
	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	events := plan.Channels[0].Events
	if len(events) != 2 {
		t.Fatalf("events = %+v, want EventSetVolume + note", events)
	}
	if events[0].Kind != tracker.EventSetVolume || events[0].Tick != 0 || events[0].Volume != 32 {
		t.Fatalf("volume event = %+v, want tick 0 volume 32", events[0])
	}
	if events[1].Kind != tracker.EventNoteOn || events[1].Volume != 32 {
		t.Fatalf("note event = %+v, want default volume 32", events[1])
	}
}

func TestCxxMidNoteAmpPoint(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1}
	project.Patterns[0].Cells[1] = tracker.Cell{Effect: 0xC, Param: 0x20}
	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	if len(plan.Automation) != 1 {
		t.Fatalf("automation = %+v, want one curve", plan.Automation)
	}
	amp := plan.Automation[0].Amp
	if len(amp) != 1 || amp[0].Tick != 12 || amp[0].Value != 50 || amp[0].Prog != 0 {
		t.Fatalf("amp points = %+v, want tick 12 value 50 prog 0", amp)
	}
}

func TestAUp(t *testing.T) {
	if got, ambiguous := volumeSlide(32, 0x30); got != 35 || ambiguous {
		t.Fatalf("volumeSlide(32,0x30) = %d,%v, want 35,false", got, ambiguous)
	}
	if got, _ := volumeSlide(63, 0x30); got != 64 {
		t.Fatalf("volumeSlide clamp = %d, want 64", got)
	}
}

func TestADown(t *testing.T) {
	if got, ambiguous := volumeSlide(32, 0x03); got != 29 || ambiguous {
		t.Fatalf("volumeSlide(32,0x03) = %d,%v, want 29,false", got, ambiguous)
	}
	if got, _ := volumeSlide(1, 0x03); got != 0 {
		t.Fatalf("volumeSlide clamp = %d, want 0", got)
	}
}

func TestABothNonzeroNoop(t *testing.T) {
	if got, ambiguous := volumeSlide(32, 0x33); got != 32 || ambiguous {
		t.Fatalf("volumeSlide(32,0x33) = %d,%v, want 32,false", got, ambiguous)
	}
}

func TestABothNibblesNetDelta(t *testing.T) {
	if got, _ := volumeSlide(32, 0x52); got != 35 {
		t.Fatalf("volumeSlide(32,0x52) = %d, want 35", got)
	}
	if got, _ := volumeSlide(32, 0x25); got != 29 {
		t.Fatalf("volumeSlide(32,0x25) = %d, want 29", got)
	}
}

func TestABothNibblesClamp(t *testing.T) {
	if got, _ := volumeSlide(63, 0x52); got != 64 {
		t.Fatalf("volumeSlide(63,0x52) = %d, want 64", got)
	}
	if got, _ := volumeSlide(1, 0x25); got != 0 {
		t.Fatalf("volumeSlide(1,0x25) = %d, want 0", got)
	}
}

func TestABothNoAmbiguousWarning(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1, Effect: 0xA, Param: 0x33}
	plan, diagnostics := Build(project, Options{})
	if hasDiagnostic(diagnostics, "W_EFFECT_AMBIGUOUS") {
		t.Fatalf("diagnostics = %v, must not emit W_EFFECT_AMBIGUOUS", diagnostics)
	}
	if len(plan.Automation) != 1 || len(plan.Automation[0].Amp) != 6 {
		t.Fatalf("automation = %+v, want 6 amp points", plan.Automation)
	}
}

func TestABothAutomationPoints(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Effect: 0xC, Param: 0x20}
	project.Patterns[0].Cells[1] = tracker.Cell{Note: 428, Instrument: 1}
	project.Patterns[0].Cells[2] = tracker.Cell{Effect: 0xA, Param: 0x52}
	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	if len(plan.Automation) != 1 {
		t.Fatalf("automation = %+v, want one curve", plan.Automation)
	}
	amp := plan.Automation[0].Amp
	if len(amp) != 6 {
		t.Fatalf("amp points = %+v, want 6 points", amp)
	}
	want := []int{32, 35, 38, 41, 44, 47}
	for i, volume := range want {
		if amp[i].Tick != 24+i*2 || amp[i].Prog != 1 || amp[i].Value != ampValue(volume) {
			t.Fatalf("amp[%d] = %+v, want tick %d volume %d prog 1", i, amp[i], 24+i*2, volume)
		}
	}
}

func TestEAxEBxTickZero(t *testing.T) {
	if got := fineVolume(32, 0xA3); got != 35 {
		t.Fatalf("fineVolume EA3 = %d, want 35", got)
	}
	if got := fineVolume(32, 0xB3); got != 29 {
		t.Fatalf("fineVolume EB3 = %d, want 29", got)
	}
	if got := fineVolume(63, 0xAF); got != 64 {
		t.Fatalf("fineVolume clamp up = %d, want 64", got)
	}
	if got := fineVolume(1, 0xBF); got != 0 {
		t.Fatalf("fineVolume clamp down = %d, want 0", got)
	}

	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1, Effect: 0xC, Param: 0x20}
	project.Patterns[0].Cells[1] = tracker.Cell{Effect: 0xE, Param: 0xA3}
	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	if len(plan.Automation) != 1 || len(plan.Automation[0].Amp) != 2 {
		t.Fatalf("automation = %+v, want tick 0 and tick 12 amp points", plan.Automation)
	}
	second := plan.Automation[0].Amp[1]
	if second.Tick != 12 || second.Prog != 1 || math.Abs(second.Value-ampValue(35)) > 1e-9 {
		t.Fatalf("fine amp point = %+v, want tick 12 value %v prog 1", second, ampValue(35))
	}
}

func TestVolumeSlideEventPoints(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1, Effect: 0xA, Param: 0x30}
	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	if len(plan.Automation) != 1 {
		t.Fatalf("automation = %+v, want one curve", plan.Automation)
	}
	amp := plan.Automation[0].Amp
	if len(amp) != 6 {
		t.Fatalf("amp points = %+v, want 6 points", amp)
	}
	wantVolumes := []int{64, 64, 64, 64, 64, 64}
	for i, want := range wantVolumes {
		if amp[i].Tick != i*2 || amp[i].Prog != 1 || amp[i].Value != ampValue(want) {
			t.Fatalf("amp[%d] = %+v, want tick %d value %v prog 1", i, amp[i], i*2, ampValue(want))
		}
	}
}
