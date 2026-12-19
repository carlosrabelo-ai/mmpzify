package mod

import "testing"

func TestPatternCellCount(t *testing.T) {
	project, diagnostics, err := ParseBytes(testHeader(), "fixture.mod", Options{})
	if err != nil {
		t.Fatalf("ParseBytes() error = %v", err)
	}
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %v, want none", diagnostics)
	}
	if len(project.Patterns) != 3 {
		t.Fatalf("patterns = %d, want 3", len(project.Patterns))
	}
	for i, pattern := range project.Patterns {
		if pattern.Rows != patternRows {
			t.Fatalf("pattern %d rows = %d, want %d", i, pattern.Rows, patternRows)
		}
		if got, want := len(pattern.Cells), patternRows*project.Channels; got != want {
			t.Fatalf("pattern %d cells = %d, want %d", i, got, want)
		}
	}
}

func TestSamplePCMSize(t *testing.T) {
	project, diagnostics, err := ParseBytes(testHeader(), "fixture.mod", Options{})
	if err != nil {
		t.Fatalf("ParseBytes() error = %v", err)
	}
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %v, want none", diagnostics)
	}
	for i := 1; i < len(project.Samples); i++ {
		sample := project.Samples[i]
		if got, want := len(sample.PCM), sample.Length; got != want {
			t.Fatalf("sample %d PCM size = %d, want %d", i, got, want)
		}
	}
}
