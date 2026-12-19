package sequencer

import (
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func TestDefaultBPM(t *testing.T) {
	project := orderProject([]int{0}, 1, 1)
	played, _ := simulateOrder(project, Options{})
	points, diagnostics := buildTempo(project, played, Options{})
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %v, want none", diagnostics)
	}
	if len(points) != 1 {
		t.Fatalf("points = %v, want one", points)
	}
	if points[0] != (tracker.TempoPoint{Tick: 0, BPM: 125, Speed: 6, BPMLmms: 125}) {
		t.Fatalf("point = %+v, want tick 0 bpm 125 speed 6 bpm_lmms 125", points[0])
	}
}

func TestFXXSpeedAndBPM(t *testing.T) {
	project := orderProject([]int{0}, 1, 1)
	project.Patterns[0].Cells[4] = tracker.Cell{Effect: 0xF, Param: 0x03}
	project.Patterns[0].Cells[8] = tracker.Cell{Effect: 0xF, Param: 0x96}

	played, _ := simulateOrder(project, Options{})
	points, diagnostics := buildTempo(project, played, Options{})
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %v, want none", diagnostics)
	}
	if len(points) != 3 {
		t.Fatalf("points = %v, want three", points)
	}
	if points[1].Tick != 48 || points[1].BPM != 125 || points[1].Speed != 3 || points[1].BPMLmms != 250 {
		t.Fatalf("point 1 = %+v, want tick 48 bpm 125 speed 3 bpm_lmms 250", points[1])
	}
	if points[2].Tick != 96 || points[2].BPM != 150 || points[2].Speed != 3 || points[2].BPMLmms != 300 {
		t.Fatalf("point 2 = %+v, want tick 96 bpm 150 speed 3 bpm_lmms 300", points[2])
	}
}

func TestBPMClamp(t *testing.T) {
	t.Run("high", func(t *testing.T) {
		project := orderProject([]int{0}, 1, 1)
		project.Patterns[0].Cells[4] = tracker.Cell{Effect: 0xF, Param: 0x01}
		project.Patterns[0].Cells[8] = tracker.Cell{Effect: 0xF, Param: 0xFF}

		played, _ := simulateOrder(project, Options{})
		points, diagnostics := buildTempo(project, played, Options{})
		if !hasDiagnostic(diagnostics, "W_BPM_CLAMPED") {
			t.Fatalf("diagnostics = %v, want W_BPM_CLAMPED", diagnostics)
		}
		if points[len(points)-1].BPMLmms != 999 {
			t.Fatalf("bpm_lmms = %v, want 999", points[len(points)-1].BPMLmms)
		}
	})

	t.Run("low", func(t *testing.T) {
		project := orderProject([]int{0}, 1, 1)
		project.Patterns[0].Cells[4] = tracker.Cell{Effect: 0xF, Param: 0x1F}
		project.Patterns[0].Cells[8] = tracker.Cell{Effect: 0xF, Param: 0x20}

		played, _ := simulateOrder(project, Options{})
		points, diagnostics := buildTempo(project, played, Options{})
		if !hasDiagnostic(diagnostics, "W_BPM_CLAMPED") {
			t.Fatalf("diagnostics = %v, want W_BPM_CLAMPED", diagnostics)
		}
		if points[len(points)-1].BPMLmms != 10 {
			t.Fatalf("bpm_lmms = %v, want 10", points[len(points)-1].BPMLmms)
		}
	})
}

func TestTempoPointsSorted(t *testing.T) {
	project := orderProject([]int{0}, 1, 1)
	project.Patterns[0].Cells[4] = tracker.Cell{Effect: 0xF, Param: 0x03}
	project.Patterns[0].Cells[8] = tracker.Cell{Effect: 0xF, Param: 0x96}

	played, _ := simulateOrder(project, Options{})
	points, _ := buildTempo(project, played, Options{})
	if len(points) != 3 {
		t.Fatalf("points = %v, want three", points)
	}
	for i := 1; i < len(points); i++ {
		if points[i].Tick <= points[i-1].Tick {
			t.Fatalf("points not sorted: %v", points)
		}
	}
	if played[4].Tick != 48 || played[8].Tick != 96 {
		t.Fatalf("row ticks = %d/%d, want 48/96", played[4].Tick, played[8].Tick)
	}
}

func TestF00NoopWarning(t *testing.T) {
	project := orderProject([]int{0}, 1, 1)
	project.Patterns[0].Cells[4] = tracker.Cell{Effect: 0xF, Param: 0}

	played, _ := simulateOrder(project, Options{})
	points, diagnostics := buildTempo(project, played, Options{})
	if !hasDiagnostic(diagnostics, "W_F00") {
		t.Fatalf("diagnostics = %v, want W_F00", diagnostics)
	}
	if len(points) != 1 {
		t.Fatalf("points = %v, want one", points)
	}
}

func TestEffectTickMapping(t *testing.T) {
	tests := []struct {
		name     string
		rowTick  int
		rowTicks int
		speed    int
		tick     int
		want     int
	}{
		{name: "normal row start", rowTick: 0, rowTicks: 12, speed: 6, tick: 0, want: 0},
		{name: "normal row middle", rowTick: 0, rowTicks: 12, speed: 6, tick: 3, want: 6},
		{name: "normal row last tick", rowTick: 0, rowTicks: 12, speed: 6, tick: 5, want: 10},
		{name: "row offset", rowTick: 48, rowTicks: 12, speed: 6, tick: 1, want: 50},
		{name: "extended row", rowTick: 0, rowTicks: 36, speed: 6, tick: 5, want: 30},
		{name: "speed three", rowTick: 12, rowTicks: 12, speed: 3, tick: 2, want: 20},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := modTickPosition(tt.rowTick, tt.rowTicks, tt.speed, tt.tick); got != tt.want {
				t.Fatalf("modTickPosition() = %d, want %d", got, tt.want)
			}
		})
	}
}
