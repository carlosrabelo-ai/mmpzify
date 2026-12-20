package lmms

import (
	"fmt"
	"path/filepath"
)

func externalWAVPath(opts ExportOptions, track trackSpec) string {
	name := fmt.Sprintf("%s_S%02d", opts.SourceName, track.Sample)
	if track.Offset > 0 {
		name += fmt.Sprintf("_@%d", track.Offset)
	}
	if track.Filtered {
		name += "_LPF"
	}
	if track.Mutation > 0 {
		name += fmt.Sprintf("_EF%03d", track.Mutation)
	}
	return filepath.Join(opts.SampleDir, name+".wav")
}

func externalSource(opts ExportOptions, track trackSpec) string {
	path := externalWAVPath(opts, track)
	absolute, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	return absolute
}
