package lmms

import (
	"fmt"
	"math"
	"sort"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func detunePoints(note tracker.Event) ([]tracker.DetunePoint, []diag.Diagnostic) {
	points := append([]tracker.DetunePoint(nil), note.DetunePoints...)
	if len(points) == 0 {
		if math.Abs(note.Detune) < 0.01 {
			return nil, nil
		}
		points = []tracker.DetunePoint{{Tick: 0, Value: note.Detune, Prog: 1}}
	} else {
		hasTickZero := false
		for _, point := range points {
			if point.Tick == 0 {
				hasTickZero = true
				break
			}
		}
		if !hasTickZero {
			points = append(points, tracker.DetunePoint{Tick: 0, Value: note.Detune, Prog: 1})
		}
		sort.SliceStable(points, func(i, j int) bool {
			return points[i].Tick < points[j].Tick
		})
	}

	out := make([]tracker.DetunePoint, 0, len(points))
	var diagnostics []diag.Diagnostic
	for _, point := range points {
		value := point.Value
		if value > tracker.MaxDetuning {
			value = tracker.MaxDetuning
			diagnostics = append(diagnostics, detuneClampDiagnostic(note, point))
		} else if value < -tracker.MaxDetuning {
			value = -tracker.MaxDetuning
			diagnostics = append(diagnostics, detuneClampDiagnostic(note, point))
		}
		out = append(out, tracker.DetunePoint{Tick: point.Tick, Value: value, Prog: point.Prog})
	}

	allZero := true
	for _, point := range out {
		if math.Abs(point.Value) >= 0.01 {
			allZero = false
			break
		}
	}
	if allZero {
		return nil, diagnostics
	}
	return out, diagnostics
}

func detuneClampDiagnostic(note tracker.Event, point tracker.DetunePoint) diag.Diagnostic {
	return diag.Diagnostic{
		Code:     "W_DETUNE_CLAMPED",
		Severity: diag.Warning,
		Message:  fmt.Sprintf("detuning %.2f clamped to %.0f at tick %d", point.Value, math.Copysign(tracker.MaxDetuning, point.Value), note.Tick+point.Tick),
		Context:  diag.Context{Pattern: note.SourcePattern, Row: note.SourceRow, Channel: note.Channel},
	}
}

// DetuneDiagnostics reports detuning clamp warnings for an export.
func DetuneDiagnostics(plan *tracker.Plan) []diag.Diagnostic {
	if plan == nil {
		return nil
	}
	var diagnostics []diag.Diagnostic
	for _, channel := range plan.Channels {
		for _, event := range channel.Events {
			if event.Kind != tracker.EventNoteOn {
				continue
			}
			_, eventDiagnostics := detunePoints(event)
			diagnostics = append(diagnostics, eventDiagnostics...)
		}
	}
	return diagnostics
}
