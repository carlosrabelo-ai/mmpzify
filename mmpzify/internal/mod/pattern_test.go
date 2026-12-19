package mod

import (
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
)

func TestMaxPlusOne(t *testing.T) {
	orders := make([]byte, 128)
	orders[0] = 0
	orders[1] = 2
	orders[127] = 3

	count, diagnostics, err := computePatternCount(orders, 2, 4, patternDataOffset+4*patternRows*4*4)
	if err != nil {
		t.Fatalf("computePatternCount() error = %v", err)
	}
	if count != 4 {
		t.Fatalf("pattern count = %d, want 4", count)
	}
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %v, want none", diagnostics)
	}
}

func TestFallbackToPlayed(t *testing.T) {
	orders := make([]byte, 128)
	orders[0] = 0
	orders[1] = 1
	orders[127] = 3

	count, diagnostics, err := computePatternCount(orders, 2, 4, patternDataOffset+2*patternRows*4*4)
	if err != nil {
		t.Fatalf("computePatternCount() error = %v", err)
	}
	if count != 2 {
		t.Fatalf("pattern count = %d, want 2", count)
	}
	diagnostic, ok := findDiagnostic(diagnostics, "W_PATTERN_COUNT_FALLBACK")
	if !ok {
		t.Fatalf("diagnostics = %v, want W_PATTERN_COUNT_FALLBACK", diagnostics)
	}
	if diagnostic.Severity != diag.Warning {
		t.Fatalf("severity = %v, want Warning", diagnostic.Severity)
	}
}

func TestBadOrderLimit(t *testing.T) {
	orders := make([]byte, 128)
	for i := range orders {
		orders[i] = 0xFF
	}

	count, diagnostics, err := computePatternCount(orders, 1, 4, patternDataOffset+patternRows*4*4)
	if err == nil {
		t.Fatal("computePatternCount() error = nil, want error")
	}
	if count != 0 {
		t.Fatalf("pattern count = %d, want 0", count)
	}
	diagnostic, ok := findDiagnostic(diagnostics, "E_BAD_ORDER")
	if !ok {
		t.Fatalf("diagnostics = %v, want E_BAD_ORDER", diagnostics)
	}
	if diagnostic.Severity != diag.Error {
		t.Fatalf("severity = %v, want Error", diagnostic.Severity)
	}
}

func TestCellDecode(t *testing.T) {
	cell, diagnostics := decodeCell([]byte{0x02, 0x34, 0xC5, 0x40}, 100)
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %v, want none", diagnostics)
	}
	if cell.Note != 0x234 {
		t.Fatalf("note = %d, want %d", cell.Note, 0x234)
	}
	if cell.Instrument != 12 {
		t.Fatalf("instrument = %d, want 12", cell.Instrument)
	}
	if cell.Effect != 5 {
		t.Fatalf("effect = %d, want 5", cell.Effect)
	}
	if cell.Param != 0x40 {
		t.Fatalf("param = %d, want %d", cell.Param, 0x40)
	}
}

func TestEmptyCell(t *testing.T) {
	cell, diagnostics := decodeCell([]byte{0, 0, 0, 0}, 0)
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %v, want none", diagnostics)
	}
	if !isEmptyCell(cell) {
		t.Fatalf("cell = %+v, want empty", cell)
	}
}

func TestBadSampleIndexWarning(t *testing.T) {
	cell, diagnostics := decodeCell([]byte{0x21, 0xAC, 0x00, 0x00}, 0)
	if cell.Instrument != 0 {
		t.Fatalf("instrument = %d, want 0", cell.Instrument)
	}
	if cell.Note != 0x1AC {
		t.Fatalf("note = %d, want %d", cell.Note, 0x1AC)
	}
	diagnostic, ok := findDiagnostic(diagnostics, "W_BAD_SAMPLE_INDEX")
	if !ok {
		t.Fatalf("diagnostics = %v, want W_BAD_SAMPLE_INDEX", diagnostics)
	}
	if diagnostic.Severity != diag.Warning {
		t.Fatalf("severity = %v, want Warning", diagnostic.Severity)
	}
	if diagnostic.Context.Sample != 32 {
		t.Fatalf("sample context = %d, want 32", diagnostic.Context.Sample)
	}
}

func TestUnreachablePatternDiagnosticsSuppressed(t *testing.T) {
	data := modFixture(t, "unreachable_pattern.mod")
	project, diagnostics, err := ParseBytes(data, "unreachable.mod", Options{})
	if err != nil {
		t.Fatalf("ParseBytes() error = %v; diagnostics = %v", err, diagnostics)
	}
	if hasDiagnostic(diagnostics, "W_BAD_SAMPLE_INDEX") {
		t.Fatalf("diagnostics = %v, want no W_BAD_SAMPLE_INDEX for unreachable pattern", diagnostics)
	}
	if len(project.Patterns) != 2 {
		t.Fatalf("patterns = %d, want 2 physical patterns", len(project.Patterns))
	}
	cell := project.Patterns[1].Cells[0]
	if cell.Note != 0x1AC || cell.Instrument != 0 {
		t.Fatalf("unreachable pattern cell = %+v, want decoded note 0x1AC instrument 0", cell)
	}
}

func TestPlayedPatternBadSampleStillWarns(t *testing.T) {
	data := append([]byte(nil), modFixture(t, "unreachable_pattern.mod")...)
	copy(data[patternDataOffset:patternDataOffset+4], []byte{0x21, 0xAC, 0x00, 0x00})
	project, diagnostics, err := ParseBytes(data, "reachable.mod", Options{})
	if err != nil {
		t.Fatalf("ParseBytes() error = %v", err)
	}
	count := 0
	for _, diagnostic := range diagnostics {
		if diagnostic.Code == "W_BAD_SAMPLE_INDEX" {
			count++
			if diagnostic.Context.ByteOffset != patternDataOffset {
				t.Fatalf("warning offset = %d, want %d", diagnostic.Context.ByteOffset, patternDataOffset)
			}
		}
	}
	if count != 1 {
		t.Fatalf("W_BAD_SAMPLE_INDEX count = %d, want 1; diagnostics = %v", count, diagnostics)
	}
	if project.Patterns[0].Cells[0].Instrument != 0 {
		t.Fatalf("played cell = %+v, want instrument 0", project.Patterns[0].Cells[0])
	}
}
