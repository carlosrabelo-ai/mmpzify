package lmms

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func TestExportRequiresOutputPath(t *testing.T) {
	plan := &tracker.Plan{Project: &tracker.Project{Channels: 1}}
	if err := Export(plan, ExportOptions{OutputPath: "", Interp: 1}); err == nil {
		t.Fatal("Export() error = nil, want error")
	}
	// Ensure a valid path still works with the same plan shape.
	path := filepath.Join(t.TempDir(), "ok.mmp")
	if err := Export(plan, ExportOptions{OutputPath: path, Interp: 1}); err != nil {
		t.Fatalf("Export(valid) error = %v", err)
	}
}

func TestExportOutputExistsRequiresOverwrite(t *testing.T) {
	plan := &tracker.Plan{Project: &tracker.Project{Channels: 1}}
	path := filepath.Join(t.TempDir(), "existing.mmp")
	if err := Export(plan, ExportOptions{OutputPath: path, Interp: 1}); err != nil {
		t.Fatalf("Export(first) error = %v", err)
	}
	if err := Export(plan, ExportOptions{OutputPath: path, Interp: 1}); !errors.Is(err, ErrOutputExists) {
		t.Fatalf("Export(second) error = %v, want ErrOutputExists", err)
	}
	if err := Export(plan, ExportOptions{OutputPath: path, Interp: 1, Overwrite: true}); err != nil {
		t.Fatalf("Export(overwrite) error = %v", err)
	}
}
