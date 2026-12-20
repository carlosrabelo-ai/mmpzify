package sequencer

import (
	"math"
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func TestS3MTremorPattern(t *testing.T) {
	project := eventProject()
	project.Format = tracker.FormatS3M
	project.Patterns[0].Cells[0] = tracker.Cell{
		Note: 428, Instrument: 1, Effect: tracker.EffectS3MTremor, Param: 0x12,
	}
	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	if len(plan.Automation) != 1 || len(plan.Automation[0].Amp) != 6 {
		t.Fatalf("automation = %+v, want six amp points", plan.Automation)
	}
	amp := plan.Automation[0].Amp
	wantTicks := []int{0, 2, 4, 6, 8, 10}
	wantVolume := []int{0, 0, 0, 64, 64, 0}
	for i := range wantTicks {
		if amp[i].Tick != wantTicks[i] || amp[i].Prog != 0 || amp[i].Value != ampValue(wantVolume[i]) {
			t.Fatalf("amp[%d] = %+v, want tick %d value %v prog 0", i, amp[i], wantTicks[i], ampValue(wantVolume[i]))
		}
	}
	if events := plan.Channels[0].Events; len(events) != 1 || events[0].Kind != tracker.EventNoteOn || events[0].Volume != 64 {
		t.Fatalf("events = %+v, want base note volume 64", events)
	}

	inactive := eventProject()
	inactive.Format = tracker.FormatS3M
	inactive.Patterns[0].Cells[0] = tracker.Cell{Effect: tracker.EffectS3MTremor, Param: 0x12}
	inactivePlan, _ := Build(inactive, Options{})
	if len(inactivePlan.Automation) != 0 {
		t.Fatalf("inactive automation = %+v, want none", inactivePlan.Automation)
	}
}

func TestS3MTremorRestart(t *testing.T) {
	project := eventProject()
	project.Format = tracker.FormatS3M
	cells := project.Patterns[0].Cells
	cells[0] = tracker.Cell{Note: 428, Instrument: 1, Effect: tracker.EffectS3MTremor, Param: 0x12}
	cells[1] = tracker.Cell{Effect: tracker.EffectS3MTremor, Param: 0x12}
	cells[2] = tracker.Cell{Effect: 0xE, Param: 0x40}
	cells[3] = tracker.Cell{Effect: tracker.EffectS3MTremor, Param: 0x12}
	cells[4] = tracker.Cell{Effect: tracker.EffectS3MTremor, Param: 0x15}
	cells[5] = tracker.Cell{}
	cells[6] = tracker.Cell{Effect: tracker.EffectS3MTremor, Param: 0x15}
	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	points := make(map[int]tracker.AutomationPoint)
	for _, curve := range plan.Automation {
		for _, point := range curve.Amp {
			points[point.Tick] = point
		}
	}
	assertRow := func(start int, seconds []int, want []int) {
		t.Helper()
		for i, tick := range seconds {
			point, ok := points[start+tick*2]
			if !ok {
				t.Fatalf("missing amp point at tick %d", start+tick*2)
			}
			if point.Value != ampValue(want[i]) || point.Prog != 0 {
				t.Fatalf("amp at tick %d = %+v, want value %v prog 0", start+tick*2, point, ampValue(want[i]))
			}
		}
	}
	assertRow(0, []int{0, 1, 2, 3, 4, 5}, []int{0, 0, 0, 64, 64, 0})
	assertRow(12, []int{0, 1, 2, 3, 4, 5}, []int{0, 0, 64, 64, 0, 0})
	assertRow(36, []int{0, 1, 2, 3, 4, 5}, []int{0, 0, 0, 64, 64, 0})
	assertRow(48, []int{0, 1, 2, 3, 4, 5}, []int{0, 0, 0, 0, 0, 0})
	assertRow(72, []int{0, 1, 2, 3, 4, 5}, []int{0, 0, 0, 0, 0, 0})
}

func TestS3MRetriggerTable(t *testing.T) {
	cases := []struct {
		x, want int
	}{
		{0x0, 32},
		{0x1, 31},
		{0x2, 30},
		{0x3, 28},
		{0x4, 24},
		{0x5, 16},
		{0x6, 20},
		{0x7, 16},
		{0x8, 32},
		{0x9, 33},
		{0xA, 34},
		{0xB, 36},
		{0xC, 40},
		{0xD, 48},
		{0xE, 48},
		{0xF, 64},
	}
	for _, tt := range cases {
		if got := s3mRetriggerVolume(32, tt.x); got != tt.want {
			t.Fatalf("s3mRetriggerVolume(32, %X) = %d, want %d", tt.x, got, tt.want)
		}
	}
	clamps := []struct {
		volume, x, want int
	}{
		{0, 0x1, 0},
		{10, 0x5, 0},
		{64, 0x9, 64},
		{64, 0xE, 64},
		{40, 0xF, 64},
		{1, 0x6, 0},
		{1, 0x7, 0},
	}
	for _, tt := range clamps {
		if got := s3mRetriggerVolume(tt.volume, tt.x); got != tt.want {
			t.Fatalf("s3mRetriggerVolume(%d, %X) = %d, want %d", tt.volume, tt.x, got, tt.want)
		}
	}
}

func TestS3MRetriggerTicks(t *testing.T) {
	project := eventProject()
	project.Format = tracker.FormatS3M
	project.Patterns[0].Cells[0] = tracker.Cell{
		Note: 428, Instrument: 1, Effect: tracker.EffectS3MRetrigger, Param: 0x12,
	}
	project.Patterns[0].Cells[1] = tracker.Cell{Note: 428, Instrument: 1}
	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	events := plan.Channels[0].Events
	if len(events) != 4 {
		t.Fatalf("events = %+v, want base, two retriggers and next note", events)
	}
	base := events[0]
	for i, want := range []struct {
		tick   int
		volume float64
	}{{4, 63}, {8, 62}} {
		retrigger := events[i+1]
		if retrigger.Kind != tracker.EventNoteOn || retrigger.Tick != want.tick || retrigger.Volume != want.volume {
			t.Fatalf("retrigger %d = %+v, want tick %d volume %v", i, retrigger, want.tick, want.volume)
		}
		if retrigger.Sample != base.Sample || retrigger.Period != base.Period || retrigger.Key != base.Key ||
			math.Abs(retrigger.Detune-base.Detune) > 1e-9 || retrigger.Pan != base.Pan ||
			retrigger.SampleVolume != base.SampleVolume {
			t.Fatalf("retrigger %d state copy = %+v, want copied base %+v", i, retrigger, base)
		}
		if retrigger.Cut || retrigger.CutTick != 0 || retrigger.DetunePoints != nil || retrigger.Duration != 4 {
			t.Fatalf("retrigger %d reset fields = %+v, want uncut nil detune duration 4", i, retrigger)
		}
	}
	if events[0].Duration != 4 || events[1].Duration != 4 || events[2].Duration != 4 {
		t.Fatalf("durations = %d/%d/%d, want 4/4/4", events[0].Duration, events[1].Duration, events[2].Duration)
	}
	if events[3].Kind != tracker.EventNoteOn || events[3].Tick != 12 || events[3].Volume != 62 {
		t.Fatalf("next note = %+v, want tick 12 volume 62", events[3])
	}

	noop := eventProject()
	noop.Format = tracker.FormatS3M
	noop.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1, Effect: tracker.EffectS3MRetrigger, Param: 0x10}
	plan, diagnostics = Build(noop, Options{})
	if hasError(diagnostics) || len(plan.Channels[0].Events) != 1 {
		t.Fatalf("y=0 events = %+v diagnostics = %v, want single note", plan.Channels[0].Events, diagnostics)
	}

	tooSlow := eventProject()
	tooSlow.Format = tracker.FormatS3M
	tooSlow.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1, Effect: tracker.EffectS3MRetrigger, Param: 0x16}
	plan, diagnostics = Build(tooSlow, Options{})
	if hasError(diagnostics) || len(plan.Channels[0].Events) != 1 || hasDiagnostic(diagnostics, "W_RETRIGGER_OUT_OF_ROW") {
		t.Fatalf("y>=speed events = %+v diagnostics = %v, want single note no warning", plan.Channels[0].Events, diagnostics)
	}
}
