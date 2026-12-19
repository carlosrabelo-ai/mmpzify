package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"os"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/mod"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/s3m"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func parseModuleFile(path string, opts mod.Options) (*tracker.Project, []diag.Diagnostic, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	var project *tracker.Project
	var diagnostics []diag.Diagnostic
	switch {
	case mod.Has31SampleMagic(data):
		project, diagnostics, err = mod.ParseBytes(data, path, opts)
	case s3m.Detect(data):
		project, diagnostics, err = s3m.ParseBytes(data, path, s3m.Options{Strict: opts.Strict, MaxFileSize: opts.MaxFileSize})
	default:
		project, diagnostics, err = mod.ParseBytes(data, path, opts)
	}
	if err != nil {
		return nil, diagnostics, err
	}
	sum := sha256.Sum256(data)
	project.SourceSHA256 = hex.EncodeToString(sum[:])
	return project, diagnostics, nil
}
