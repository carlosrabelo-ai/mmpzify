package sequencer

import (
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func TestOrderRepeat(t *testing.T) {
	project := orderProject([]int{0, 0}, 1, 4)
	played, diagnostics := simulateOrder(project, Options{})
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %v, want none", diagnostics)
	}
	if len(played) != 128 {
		t.Fatalf("played rows = %d, want 128", len(played))
	}
	if played[64].Order != 1 || played[64].Row != 0 {
		t.Fatalf("row 64 = %+v, want order 1 row 0", played[64])
	}
}

func TestPositionJump(t *testing.T) {
	project := orderProject([]int{0, 1}, 2, 4)
	project.Patterns[0].Cells[0] = tracker.Cell{Effect: 0xB, Param: 1}
	played, diagnostics := simulateOrder(project, Options{})
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %v, want none", diagnostics)
	}
	if len(played) != 65 {
		t.Fatalf("played rows = %d, want 65", len(played))
	}
	if played[1].Order != 1 || played[1].Row != 0 {
		t.Fatalf("row 1 = %+v, want order 1 row 0", played[1])
	}
}

func TestPatternBreakBCD(t *testing.T) {
	project := orderProject([]int{0, 1}, 2, 4)
	project.Patterns[0].Cells[0] = tracker.Cell{Effect: 0xD, Param: 0x21}
	played, diagnostics := simulateOrder(project, Options{})
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %v, want none", diagnostics)
	}
	if played[1].Order != 1 || played[1].Row != 21 {
		t.Fatalf("row 1 = %+v, want order 1 row 21", played[1])
	}
}

func TestCombinedBAndD(t *testing.T) {
	project := orderProject([]int{0, 1, 2}, 3, 4)
	project.Patterns[0].Cells[0] = tracker.Cell{Effect: 0xB, Param: 2}
	project.Patterns[0].Cells[1] = tracker.Cell{Effect: 0xD, Param: 0x21}
	played, diagnostics := simulateOrder(project, Options{})
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %v, want none", diagnostics)
	}
	if played[1].Order != 2 || played[1].Row != 21 {
		t.Fatalf("row 1 = %+v, want order 2 row 21", played[1])
	}
}

func TestOrderEndMarker(t *testing.T) {
	project := orderProject([]int{0, 0xFF}, 1, 4)
	played, diagnostics := simulateOrder(project, Options{})
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %v, want none", diagnostics)
	}
	if len(played) != 64 {
		t.Fatalf("played rows = %d, want 64", len(played))
	}
}

func TestOrderSkipMarker(t *testing.T) {
	project := orderProject([]int{0, 0xFE, 1}, 2, 4)
	played, diagnostics := simulateOrder(project, Options{})
	if !hasDiagnostic(diagnostics, "W_BAD_ORDER_ENTRY") {
		t.Fatalf("diagnostics = %v, want W_BAD_ORDER_ENTRY", diagnostics)
	}
	if len(played) != 128 {
		t.Fatalf("played rows = %d, want 128", len(played))
	}
	if played[64].Order != 2 || played[64].Row != 0 {
		t.Fatalf("row 64 = %+v, want order 2 row 0", played[64])
	}
}

func TestMultipleJumpsFirstChannelWins(t *testing.T) {
	project := orderProject([]int{0, 1, 2}, 3, 4)
	project.Patterns[0].Cells[0] = tracker.Cell{Effect: 0xB, Param: 2}
	project.Patterns[0].Cells[1] = tracker.Cell{Effect: 0xB, Param: 1}
	project.Patterns[0].Cells[2] = tracker.Cell{Effect: 0xD, Param: 0x11}
	project.Patterns[0].Cells[3] = tracker.Cell{Effect: 0xD, Param: 0x22}
	played, diagnostics := simulateOrder(project, Options{})
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %v, want none", diagnostics)
	}
	if played[1].Order != 2 || played[1].Row != 11 {
		t.Fatalf("row 1 = %+v, want first-channel jump order 2 row 11", played[1])
	}
}

func TestNoMultipleJumpsWarning(t *testing.T) {
	project := orderProject([]int{0, 1}, 2, 4)
	project.Patterns[0].Cells[0] = tracker.Cell{Effect: 0xB, Param: 1}
	project.Patterns[0].Cells[1] = tracker.Cell{Effect: 0xB, Param: 1}
	played, diagnostics := simulateOrder(project, Options{})
	if hasDiagnostic(diagnostics, "W_MULTIPLE_JUMPS") {
		t.Fatalf("diagnostics = %v, must not emit W_MULTIPLE_JUMPS", diagnostics)
	}
	if len(played) != 65 {
		t.Fatalf("played rows = %d, want 65", len(played))
	}
	if played[1].Order != 1 || played[1].Row != 0 {
		t.Fatalf("row 1 = %+v, want order 1 row 0", played[1])
	}
}

func TestBadBreakRowWarning(t *testing.T) {
	project := orderProject([]int{0, 1}, 2, 4)
	project.Patterns[0].Cells[0] = tracker.Cell{Effect: 0xD, Param: 0x80}
	played, diagnostics := simulateOrder(project, Options{})
	if !hasDiagnostic(diagnostics, "W_BAD_BREAK_ROW") {
		t.Fatalf("diagnostics = %v, want W_BAD_BREAK_ROW", diagnostics)
	}
	if played[1].Row != 63 {
		t.Fatalf("break row = %d, want 63", played[1].Row)
	}
}

func TestDXXWrap(t *testing.T) {
	project := orderProject([]int{0, 1}, 2, 4)
	project.Patterns[1].Cells[0] = tracker.Cell{Effect: 0xD, Param: 0}

	played, diagnostics := simulateOrder(project, Options{MaxRows: 66, DXXWrap: true})
	if !hasDiagnostic(diagnostics, "W_SONG_LOOP") {
		t.Fatalf("diagnostics = %v, want W_SONG_LOOP on wrapped revisit", diagnostics)
	}
	if hasDiagnostic(diagnostics, "E_ROW_LIMIT") {
		t.Fatalf("diagnostics = %v, must not hit E_ROW_LIMIT when song loops", diagnostics)
	}
	if len(played) != 65 {
		t.Fatalf("played rows = %d, want 65 (one pass then stop)", len(played))
	}

	played, diagnostics = simulateOrder(project, Options{MaxRows: 1000, DXXWrap: false})
	if !hasDiagnostic(diagnostics, "W_ORDER_OOB") {
		t.Fatalf("diagnostics = %v, want W_ORDER_OOB", diagnostics)
	}
	if len(played) != 65 {
		t.Fatalf("played rows = %d, want 65", len(played))
	}
}

func TestBxxSongLoopStopsOnce(t *testing.T) {
	project := orderProject([]int{0, 1}, 2, 4)
	project.Patterns[1].Cells[63*4] = tracker.Cell{Effect: 0xB, Param: 0}

	played, diagnostics := simulateOrder(project, Options{})
	if !hasDiagnostic(diagnostics, "W_SONG_LOOP") {
		t.Fatalf("diagnostics = %v, want W_SONG_LOOP", diagnostics)
	}
	if hasDiagnostic(diagnostics, "E_ROW_LIMIT") {
		t.Fatalf("diagnostics = %v, must not include E_ROW_LIMIT", diagnostics)
	}
	if len(played) != 128 {
		t.Fatalf("played rows = %d, want 128 (one full pass)", len(played))
	}
	if played[0].Order != 0 || played[0].Row != 0 {
		t.Fatalf("first row = %+v, want order 0 row 0", played[0])
	}
	if played[127].Order != 1 || played[127].Row != 63 {
		t.Fatalf("last row = %+v, want order 1 row 63", played[127])
	}
}

func TestOrderOutOfBounds(t *testing.T) {
	project := orderProject([]int{0, 5}, 1, 4)
	played, diagnostics := simulateOrder(project, Options{})
	if !hasDiagnostic(diagnostics, "W_ORDER_OOB") {
		t.Fatalf("diagnostics = %v, want W_ORDER_OOB", diagnostics)
	}
	if len(played) != 64 {
		t.Fatalf("played rows = %d, want 64", len(played))
	}
}

func TestJumpPrecedenceOverLoop(t *testing.T) {
	project := orderProject([]int{0, 1}, 2, 2)
	project.Patterns[0].Cells[0] = tracker.Cell{Effect: 0xE, Param: 0x60}
	project.Patterns[0].Cells[2*2] = tracker.Cell{Effect: 0xE, Param: 0x62}
	project.Patterns[0].Cells[2*2+1] = tracker.Cell{Effect: 0xB, Param: 1}

	played, diagnostics := simulateOrder(project, Options{})
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %v, want none", diagnostics)
	}
	if len(played) != 67 {
		t.Fatalf("played rows = %d, want 67", len(played))
	}
	if played[3].Order != 1 || played[3].Row != 0 {
		t.Fatalf("row 3 = %+v, want order 1 row 0", played[3])
	}
}

func orderProject(orders []int, patternCount, channels int) *tracker.Project {
	patterns := make([]tracker.Pattern, patternCount)
	for i := range patterns {
		patterns[i] = tracker.Pattern{
			Rows:  patternRows,
			Cells: make([]tracker.Cell, patternRows*channels),
		}
	}
	return &tracker.Project{
		Channels:   channels,
		SongLength: len(orders),
		Orders:     orders,
		Patterns:   patterns,
	}
}

func hasDiagnostic(diagnostics []diag.Diagnostic, code string) bool {
	for _, diagnostic := range diagnostics {
		if diagnostic.Code == code {
			return true
		}
	}
	return false
}
