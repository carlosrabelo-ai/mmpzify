package sequencer

import (
	"fmt"
	"strconv"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

const (
	defaultBPM   = 125
	defaultSpeed = 6
	minBPM       = 10.0
	maxBPM       = 999.0
	ticksPerRow  = 12
)

func buildTempo(project *tracker.Project, played []playedRow, opts Options) ([]tracker.TempoPoint, []diag.Diagnostic) {
	if project == nil {
		return nil, nil
	}

	bpm, speed := defaultBPM, defaultSpeed
	if project.Metadata != nil {
		if value, err := strconv.Atoi(project.Metadata["tempo"]); err == nil && value > 0 {
			bpm = value
		}
		if value, err := strconv.Atoi(project.Metadata["speed"]); err == nil && value > 0 {
			speed = value
		}
	}
	lastBPM, lastSpeed := 0, 0
	tick := 0
	var points []tracker.TempoPoint
	var diagnostics []diag.Diagnostic

	for i := range played {
		played[i].Tick = tick
		played[i].Ticks = ticksPerRow * played[i].Delay

		rowBPM, rowSpeed, f00, rowDiagnostics := rowTempo(project, played[i])
		diagnostics = append(diagnostics, rowDiagnostics...)
		if f00 {
			diagnostics = append(diagnostics, diag.Diagnostic{
				Code:     "W_F00",
				Severity: diag.Warning,
				Message:  "F00 is a no-op",
				Context:  diag.Context{Pattern: played[i].Order, Row: played[i].Row},
			})
		}
		if rowSpeed != 0 {
			speed = rowSpeed
		}
		if rowBPM != 0 {
			bpm = rowBPM
		}
		played[i].Speed = speed

		lmmsBPM, clamped := clampBPM(bpm, speed)
		changed := len(points) == 0 || bpm != lastBPM || speed != lastSpeed
		if changed {
			if clamped {
				diagnostics = append(diagnostics, diag.Diagnostic{
					Code:     "W_BPM_CLAMPED",
					Severity: diag.Warning,
					Message:  fmt.Sprintf("BPM %.2f clamped to %.0f", 6*float64(bpm)/float64(speed), lmmsBPM),
					Context:  diag.Context{Pattern: played[i].Order, Row: played[i].Row},
				})
			}
			points = append(points, tracker.TempoPoint{
				Tick:    tick,
				BPM:     bpm,
				Speed:   speed,
				BPMLmms: lmmsBPM,
			})
			lastBPM = bpm
			lastSpeed = speed
		}

		tick += played[i].Ticks
	}
	return points, diagnostics
}

func rowTempo(project *tracker.Project, row playedRow) (int, int, bool, []diag.Diagnostic) {
	if row.Order < 0 || row.Order >= len(project.Orders) {
		return 0, 0, false, nil
	}
	patternIndex := project.Orders[row.Order]
	if patternIndex < 0 || patternIndex >= len(project.Patterns) {
		return 0, 0, false, nil
	}
	pattern := project.Patterns[patternIndex]
	for channel := 0; channel < project.Channels; channel++ {
		index := row.Row*project.Channels + channel
		if index >= len(pattern.Cells) {
			break
		}
		cell := pattern.Cells[index]
		if cell.Effect != 0xF {
			continue
		}
		switch {
		case cell.Param == 0:
			return 0, 0, true, nil
		case cell.Param < 0x20:
			return 0, cell.Param, false, nil
		default:
			return cell.Param, 0, false, nil
		}
	}
	return 0, 0, false, nil
}

func clampBPM(bpm, speed int) (float64, bool) {
	value := 6 * float64(bpm) / float64(speed)
	if value < minBPM {
		return minBPM, true
	}
	if value > maxBPM {
		return maxBPM, true
	}
	return value, false
}

func modTickPosition(rowTick, rowTicks, speed, tick int) int {
	if speed <= 0 {
		speed = defaultSpeed
	}
	return rowTick + tick*rowTicks/speed
}
