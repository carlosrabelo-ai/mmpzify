package sequencer

import (
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func TestEE2ExtendsRow(t *testing.T) {
	project := orderProject([]int{0}, 1, 1)
	project.Patterns[0].Cells[5] = tracker.Cell{Effect: 0xE, Param: 0xE2}

	played, diagnostics := simulateOrder(project, Options{})
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %v, want none", diagnostics)
	}
	if len(played) != 64 {
		t.Fatalf("played rows = %d, want 64", len(played))
	}
	if played[5].Delay != 3 {
		t.Fatalf("row 5 delay = %d, want 3", played[5].Delay)
	}
	if played[4].Delay != 1 || played[6].Delay != 1 {
		t.Fatalf("neighbour delays = %d/%d, want 1/1", played[4].Delay, played[6].Delay)
	}
}

func TestFirstEExWins(t *testing.T) {
	t.Run("both channels", func(t *testing.T) {
		project := orderProject([]int{0}, 1, 2)
		project.Patterns[0].Cells[3*2] = tracker.Cell{Effect: 0xE, Param: 0xE1}
		project.Patterns[0].Cells[3*2+1] = tracker.Cell{Effect: 0xE, Param: 0xE4}

		played, diagnostics := simulateOrder(project, Options{})
		if len(diagnostics) != 0 {
			t.Fatalf("diagnostics = %v, want none", diagnostics)
		}
		if played[3].Delay != 2 {
			t.Fatalf("row 3 delay = %d, want 2", played[3].Delay)
		}
	})

	t.Run("second channel only", func(t *testing.T) {
		project := orderProject([]int{0}, 1, 2)
		project.Patterns[0].Cells[3*2+1] = tracker.Cell{Effect: 0xE, Param: 0xE4}

		played, diagnostics := simulateOrder(project, Options{})
		if len(diagnostics) != 0 {
			t.Fatalf("diagnostics = %v, want none", diagnostics)
		}
		if played[3].Delay != 5 {
			t.Fatalf("row 3 delay = %d, want 5", played[3].Delay)
		}
	})
}
