package sequencer

import (
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func TestE60E62Loop(t *testing.T) {
	project := orderProject([]int{0}, 1, 1)
	project.Patterns[0].Cells[4] = tracker.Cell{Effect: 0xE, Param: 0x60}
	project.Patterns[0].Cells[8] = tracker.Cell{Effect: 0xE, Param: 0x62}

	played, diagnostics := simulateOrder(project, Options{})
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %v, want none", diagnostics)
	}
	if len(played) != 74 {
		t.Fatalf("played rows = %d, want 74", len(played))
	}
	counts := map[int]int{}
	for _, row := range played {
		counts[row.Row]++
	}
	if counts[4] != 3 {
		t.Fatalf("row 4 played %d times, want 3", counts[4])
	}
	if counts[8] != 3 {
		t.Fatalf("row 8 played %d times, want 3", counts[8])
	}
}

func TestLoopDoesNotCrossPatterns(t *testing.T) {
	project := orderProject([]int{0, 1}, 2, 1)
	project.Patterns[0].Cells[4] = tracker.Cell{Effect: 0xE, Param: 0x60}
	project.Patterns[1].Cells[8] = tracker.Cell{Effect: 0xE, Param: 0x62}

	played, diagnostics := simulateOrder(project, Options{})
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %v, want none", diagnostics)
	}
	if len(played) != 128 {
		t.Fatalf("played rows = %d, want 128", len(played))
	}
}

func TestLoopStateResetsPerOrder(t *testing.T) {
	project := orderProject([]int{0, 1}, 2, 1)
	for _, pattern := range project.Patterns {
		pattern.Cells[0] = tracker.Cell{Effect: 0xE, Param: 0x60}
		pattern.Cells[2] = tracker.Cell{Effect: 0xE, Param: 0x61}
	}

	played, diagnostics := simulateOrder(project, Options{})
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %v, want none", diagnostics)
	}
	counts := map[int]int{}
	for _, row := range played {
		counts[row.Row]++
	}
	if counts[0] != 4 {
		t.Fatalf("row 0 played %d times, want 4", counts[0])
	}
	if counts[2] != 4 {
		t.Fatalf("row 2 played %d times, want 4", counts[2])
	}
	if len(played) != 134 {
		t.Fatalf("played rows = %d, want 134", len(played))
	}
}
