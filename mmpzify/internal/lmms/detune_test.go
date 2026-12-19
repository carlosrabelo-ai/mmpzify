package lmms

import (
	"strings"
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func detunePlan(events ...tracker.Event) *tracker.Plan {
	if len(events) == 0 {
		events = []tracker.Event{{
			Kind: tracker.EventNoteOn, Tick: 0, Channel: 0, Sample: 1,
			Key: 57, Volume: 64, SampleVolume: 64, Duration: 96,
		}}
	}
	return noteTestPlan(64, events...)
}

func TestDetuneInlineSchema12(t *testing.T) {
	plan := detunePlan(tracker.Event{
		Kind: tracker.EventNoteOn, Tick: 0, Channel: 0, Sample: 1,
		Key: 57, Detune: 0.25, Volume: 64, SampleVolume: 64, Duration: 12,
	})
	text := exportNoteTestXML(t, plan)
	want := `<note key="57" vol="100" pan="0" len="12" pos="0">` +
		`<automationpattern><detuning pos="0" len="12" name="Note detuning" prog="1" tens="0" mute="0">` +
		`<time pos="0" value="0.25"/></detuning></automationpattern></note>`
	if !strings.Contains(text, want) {
		t.Fatalf("XML missing inline detune %q\n%s", want, text)
	}

	pointsPlan := detunePlan(tracker.Event{
		Kind: tracker.EventNoteOn, Tick: 0, Channel: 0, Sample: 1,
		Key: 57, Detune: 0.1, Volume: 64, SampleVolume: 64, Duration: 96,
		DetunePoints: []tracker.DetunePoint{
			{Tick: 0, Value: 0, Prog: 1},
			{Tick: 12, Value: 0.8, Prog: 1},
			{Tick: 24, Value: 1.6, Prog: 1},
		},
	})
	pointsText := exportNoteTestXML(t, pointsPlan)
	for _, part := range []string{
		`<detuning pos="0" len="96" name="Note detuning" prog="1" tens="0" mute="0">`,
		`<time pos="0" value="0"/>`,
		`<time pos="12" value="0.8"/>`,
		`<time pos="24" value="1.6"/>`,
	} {
		if !strings.Contains(pointsText, part) {
			t.Fatalf("XML missing %q\n%s", part, pointsText)
		}
	}

	insertedPlan := detunePlan(tracker.Event{
		Kind: tracker.EventNoteOn, Tick: 0, Channel: 0, Sample: 1,
		Key: 57, Detune: 0.3, Volume: 64, SampleVolume: 64, Duration: 48,
		DetunePoints: []tracker.DetunePoint{
			{Tick: 24, Value: 1.2, Prog: 1},
		},
	})
	insertedText := exportNoteTestXML(t, insertedPlan)
	for _, part := range []string{
		`<time pos="0" value="0.3"/>`,
		`<time pos="24" value="1.2"/>`,
	} {
		if !strings.Contains(insertedText, part) {
			t.Fatalf("XML missing inserted base point %q\n%s", part, insertedText)
		}
	}
}

func TestDetuneOmittedWhenZero(t *testing.T) {
	for _, detune := range []float64{0, 0.004, -0.009} {
		plan := detunePlan(tracker.Event{
			Kind: tracker.EventNoteOn, Tick: 0, Channel: 0, Sample: 1,
			Key: 57, Detune: detune, Volume: 64, SampleVolume: 64, Duration: 12,
		})
		text := exportNoteTestXML(t, plan)
		if strings.Contains(text, "automationpattern") || strings.Contains(text, "detuning") {
			t.Fatalf("detune %v: expected no detune automation\n%s", detune, text)
		}
	}

	allZeroPoints := detunePlan(tracker.Event{
		Kind: tracker.EventNoteOn, Tick: 0, Channel: 0, Sample: 1,
		Key: 57, Detune: 0.005, Volume: 64, SampleVolume: 64, Duration: 24,
		DetunePoints: []tracker.DetunePoint{
			{Tick: 0, Value: 0.002, Prog: 1},
			{Tick: 12, Value: -0.004, Prog: 1},
		},
	})
	if text := exportNoteTestXML(t, allZeroPoints); strings.Contains(text, "detuning") {
		t.Fatalf("all-zero points should be omitted\n%s", text)
	}
}

func TestLinearPointsSchema12(t *testing.T) {
	plan := detunePlan(tracker.Event{
		Kind: tracker.EventNoteOn, Tick: 0, Channel: 0, Sample: 1,
		Key: 57, Volume: 64, SampleVolume: 64, Duration: 96,
		DetunePoints: []tracker.DetunePoint{
			{Tick: 0, Value: 0, Prog: 1},
			{Tick: 12, Value: 0.8, Prog: 1},
			{Tick: 24, Value: 1.6, Prog: 1},
		},
	})
	text := exportNoteTestXML(t, plan)
	for _, part := range []string{
		`<detuning pos="0" len="96" name="Note detuning" prog="1" tens="0" mute="0">`,
		`<time pos="0" value="0"/>`,
		`<time pos="12" value="0.8"/>`,
		`<time pos="24" value="1.6"/>`,
	} {
		if !strings.Contains(text, part) {
			t.Fatalf("XML missing %q\n%s", part, text)
		}
	}
}

func TestDiscretePointsSchema12(t *testing.T) {
	plan := detunePlan(tracker.Event{
		Kind: tracker.EventNoteOn, Tick: 0, Channel: 0, Sample: 1,
		Key: 57, Volume: 64, SampleVolume: 64, Duration: 96,
		DetunePoints: []tracker.DetunePoint{
			{Tick: 0, Value: 0, Prog: 0},
			{Tick: 12, Value: 4, Prog: 0},
			{Tick: 24, Value: 7, Prog: 0},
		},
	})
	text := exportNoteTestXML(t, plan)
	for _, part := range []string{
		`<detuning pos="0" len="96" name="Note detuning" prog="0" tens="0" mute="0">`,
		`<time pos="0" value="0"/>`,
		`<time pos="12" value="4"/>`,
		`<time pos="24" value="7"/>`,
	} {
		if !strings.Contains(text, part) {
			t.Fatalf("XML missing %q\n%s", part, text)
		}
	}
}

func TestDetunePointClampWarning(t *testing.T) {
	plan := detunePlan(tracker.Event{
		Kind: tracker.EventNoteOn, Tick: 0, Channel: 0, Sample: 1,
		Key: 57, Volume: 64, SampleVolume: 64, Duration: 96,
		DetunePoints: []tracker.DetunePoint{
			{Tick: 0, Value: 0, Prog: 1},
			{Tick: 12, Value: 75, Prog: 1},
			{Tick: 24, Value: -75, Prog: 1},
		},
	})
	points, diagnostics := detunePoints(plan.Channels[0].Events[0])
	if len(points) != 3 || points[1].Value != 60 || points[2].Value != -60 {
		t.Fatalf("points = %+v, want clamped to +/-60", points)
	}
	if len(diagnostics) != 2 || diagnostics[0].Code != "W_DETUNE_CLAMPED" || diagnostics[1].Code != "W_DETUNE_CLAMPED" || diagnostics[0].Severity != diag.Warning {
		t.Fatalf("diagnostics = %+v, want two W_DETUNE_CLAMPED warnings", diagnostics)
	}
	if got := DetuneDiagnostics(plan); len(got) != 2 {
		t.Fatalf("DetuneDiagnostics() = %+v, want two warnings", got)
	}
	if got := ExportDiagnostics(plan); len(got) != 2 {
		t.Fatalf("ExportDiagnostics() = %+v, want two warnings", got)
	}
	text := exportNoteTestXML(t, plan)
	if !strings.Contains(text, `<time pos="12" value="60"/>`) || !strings.Contains(text, `<time pos="24" value="-60"/>`) {
		t.Fatalf("XML missing clamped detune values\n%s", text)
	}
}
