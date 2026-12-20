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

func TestS3MTremoloScale(t *testing.T) {
	project := eventProject()
	project.Format = tracker.FormatS3M
	project.Patterns[0].Cells[0] = tracker.Cell{
		Note: 428, Instrument: 1, Volume: 32, VolumeSet: true,
		Effect: tracker.EffectS3MTremolo, Param: 0x11,
	}
	project.Patterns[0].Cells[1] = tracker.Cell{Note: 428, Instrument: 1}
	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	if len(plan.Automation) != 1 || len(plan.Automation[0].Amp) != 6 {
		t.Fatalf("automation = %+v, want six amp points", plan.Automation)
	}
	wantTicks := []int{0, 2, 4, 6, 8, 10}
	wantVolume := []int{32, 35, 37, 39, 39, 39}
	for i := range wantTicks {
		point := plan.Automation[0].Amp[i]
		if point.Tick != wantTicks[i] || point.Prog != 1 || point.Value != ampValue(wantVolume[i]) {
			t.Fatalf("amp[%d] = %+v, want tick %d value %v prog 1", i, point, wantTicks[i], ampValue(wantVolume[i]))
		}
	}
	events := plan.Channels[0].Events
	if events[len(events)-1].Kind != tracker.EventNoteOn || events[len(events)-1].Volume != 32 {
		t.Fatalf("next note = %+v, want unchanged channel volume 32", events[len(events)-1])
	}

	ramp := eventProject()
	ramp.Format = tracker.FormatS3M
	ramp.Patterns[0].Cells[0] = tracker.Cell{
		Note: 428, Instrument: 1, Volume: 32, VolumeSet: true,
		Effect: 0xE, Param: 0x71,
	}
	ramp.Patterns[0].Cells[1] = tracker.Cell{Effect: tracker.EffectS3MTremolo, Param: 0x11}
	plan, _ = Build(ramp, Options{})
	points := make(map[int]tracker.AutomationPoint)
	for _, curve := range plan.Automation {
		for _, point := range curve.Amp {
			points[point.Tick] = point
		}
	}
	for tick, volume := range map[int]int{12: 32, 14: 31, 16: 30} {
		point, ok := points[tick]
		if !ok || point.Prog != 1 || point.Value != ampValue(volume) {
			t.Fatalf("ramp amp at tick %d = %+v, want volume %d", tick, point, volume)
		}
	}
}

func TestS3MFineVibratoScale(t *testing.T) {
	project := eventProject()
	project.Format = tracker.FormatS3M
	project.Patterns[0].Cells[0] = tracker.Cell{
		Note: 428, Instrument: 1, Effect: tracker.EffectS3MFineVibrato, Param: 0x48,
	}
	project.Patterns[0].Cells[1] = tracker.Cell{Effect: tracker.EffectS3MFineVibrato, Param: 0x48}
	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	events := plan.Channels[0].Events
	if len(events) != 1 || events[0].Kind != tracker.EventNoteOn {
		t.Fatalf("events = %+v, want one note", events)
	}
	points := events[0].DetunePoints
	wantPeriods := []int{428, 434, 439, 442, 443, 442, 428, 439, 434, 428, 422, 417}
	if len(points) != len(wantPeriods) {
		t.Fatalf("DetunePoints = %+v, want %d points", points, len(wantPeriods))
	}
	for i, period := range wantPeriods {
		wantTick := i * 2
		wantValue := detuneForPeriod(period, events[0].Key)
		if points[i].Tick != wantTick || points[i].Prog != 1 || math.Abs(points[i].Value-wantValue) > 1e-9 {
			t.Fatalf("point %d = %+v, want tick %d value %v prog 1", i, points[i], wantTick, wantValue)
		}
	}

	ramp := eventProject()
	ramp.Format = tracker.FormatS3M
	ramp.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1, Effect: 0xE, Param: 0x41}
	ramp.Patterns[0].Cells[1] = tracker.Cell{Effect: tracker.EffectS3MFineVibrato, Param: 0x48}
	plan, _ = Build(ramp, Options{})
	events = plan.Channels[0].Events
	found := false
	for _, point := range events[0].DetunePoints {
		if point.Tick == 14 {
			found = true
			if point.Prog != 1 || math.Abs(point.Value-detuneForPeriod(426, events[0].Key)) > 1e-9 {
				t.Fatalf("ramp point tick 14 = %+v, want period 426 detune", point)
			}
		}
	}
	if !found {
		t.Fatalf("DetunePoints = %+v, missing ramp tick 14", events[0].DetunePoints)
	}
}

func TestS3MZeroParameters(t *testing.T) {
	build := func(cell tracker.Cell) (*tracker.Plan, []tracker.Event) {
		t.Helper()
		project := eventProject()
		project.Format = tracker.FormatS3M
		project.Patterns[0].Cells[0] = cell
		plan, diagnostics := Build(project, Options{})
		if hasError(diagnostics) {
			t.Fatalf("diagnostics = %v, want no error", diagnostics)
		}
		return plan, plan.Channels[0].Events
	}

	plan, events := build(tracker.Cell{Note: 428, Instrument: 1, Effect: tracker.EffectS3MRetrigger})
	if len(events) != 1 {
		t.Fatalf("Q00 events = %+v, want one note", events)
	}

	plan, events = build(tracker.Cell{Note: 428, Instrument: 1, Effect: tracker.EffectS3MTremolo})
	if len(plan.Automation) != 0 || len(events) != 1 {
		t.Fatalf("R00 automation=%+v events=%+v, want no automation", plan.Automation, events)
	}

	plan, events = build(tracker.Cell{Note: 428, Instrument: 1, Effect: tracker.EffectS3MFineVibrato})
	if len(events) != 1 || events[0].DetunePoints != nil {
		t.Fatalf("U00 events = %+v, want note without detune points", events)
	}

	plan, events = build(tracker.Cell{Note: 428, Instrument: 1, Effect: tracker.EffectS3MTremor, Param: 0x00})
	if len(plan.Automation) != 1 || len(plan.Automation[0].Amp) != 6 {
		t.Fatalf("I00 automation = %+v, want six amp points", plan.Automation)
	}
	want := []int{0, 64, 0, 64, 0, 64}
	for i, point := range plan.Automation[0].Amp {
		if point.Tick != i*2 || point.Prog != 0 || point.Value != ampValue(want[i]) {
			t.Fatalf("I00 amp[%d] = %+v, want tick %d value %v", i, point, i*2, ampValue(want[i]))
		}
	}
}

func TestS3MSpecialEffectsRouting(t *testing.T) {
	state := channelState{noteActive: true, period: 428, effectMemory: map[string]int{}}
	if _, diagnostics := dispatchPitch(&state, 0xE, 0x30, 6, 0, 0, 0, 0); len(diagnostics) != 0 || state.glissando {
		t.Fatalf("E30 glissando=%v diagnostics=%+v, want false/none", state.glissando, diagnostics)
	}
	if _, diagnostics := dispatchPitch(&state, 0xE, 0x31, 6, 0, 0, 0, 0); len(diagnostics) != 0 || !state.glissando {
		t.Fatalf("E31 glissando=%v diagnostics=%+v, want true/none", state.glissando, diagnostics)
	}
	if _, _ = dispatchPitch(&state, 0xE, 0x42, 6, 0, 0, 0, 0); state.vibratoWaveform != 2 {
		t.Fatalf("E42 vibratoWaveform = %d, want 2", state.vibratoWaveform)
	}
	if _, _ = dispatchPitch(&state, 0xE, 0x71, 6, 0, 0, 0, 0); state.tremoloWaveform != 1 {
		t.Fatalf("E71 tremoloWaveform = %d, want 1", state.tremoloWaveform)
	}

	panProject := eventProject()
	panProject.Format = tracker.FormatS3M
	panProject.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1, Effect: 0xE, Param: 0x8F}
	plan, diagnostics := Build(panProject, Options{})
	if hasError(diagnostics) || plan.Channels[0].Events[0].Pan != 100 {
		t.Fatalf("E8F events = %+v diagnostics = %v, want note pan 100", plan.Channels[0].Events, diagnostics)
	}

	cutProject := eventProject()
	cutProject.Format = tracker.FormatS3M
	cutProject.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1, Effect: 0xE, Param: 0xC2}
	plan, diagnostics = Build(cutProject, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	note := plan.Channels[0].Events[0]
	if !note.Cut || note.CutTick != 4 || note.Duration != 4 {
		t.Fatalf("EC2 note = %+v, want cut at tick 4 duration 4", note)
	}

	delayProject := eventProject()
	delayProject.Format = tracker.FormatS3M
	delayProject.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1, Effect: 0xE, Param: 0xD2}
	plan, diagnostics = Build(delayProject, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	note = plan.Channels[0].Events[0]
	if note.Tick != 4 {
		t.Fatalf("ED2 note = %+v, want note at tick 4", note)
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
