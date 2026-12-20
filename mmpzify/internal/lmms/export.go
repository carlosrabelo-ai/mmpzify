package lmms

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/wav"
)

// ErrOutputExists indicates a target output or sample file already exists.
var ErrOutputExists = errors.New("E_OUTPUT_EXISTS")

const (
	schema12Version = "1.0"
	schema12Creator = "1.2.2"
)

// ExportOptions controls project serialization.
type ExportOptions struct {
	OutputPath  string
	SampleDir   string
	WAVRate     int
	Interp      int
	MaxXMLBytes int
	Overwrite   bool
	SourceName  string
}

// Export writes a plan to an LMMS project.
func Export(plan *tracker.Plan, opts ExportOptions) error {
	if opts.OutputPath == "" {
		return errors.New("lmms: output path is required")
	}
	if opts.SampleDir == "" {
		opts.SampleDir = strings.TrimSuffix(opts.OutputPath, filepath.Ext(opts.OutputPath)) + ".samples"
	}
	if opts.SourceName == "" {
		opts.SourceName = strings.TrimSuffix(filepath.Base(opts.OutputPath), filepath.Ext(opts.OutputPath))
	}
	if !opts.Overwrite {
		if _, err := os.Stat(opts.OutputPath); err == nil {
			return fmt.Errorf("%w: output %s already exists", ErrOutputExists, opts.OutputPath)
		} else if !os.IsNotExist(err) {
			return err
		}
	}
	tracks, _ := buildTracks(plan)
	if _, err := validateNoteTracks(plan, tracks); err != nil {
		return err
	}
	layout, err := buildAutomationLayoutChecked(plan, tracks)
	if err != nil {
		return err
	}
	instruments, _ := buildInstruments(plan)
	type wavTarget struct {
		path   string
		sample tracker.Sample
	}
	var targets []wavTarget
	written := make(map[string]struct{})
	for _, inst := range instruments {
		if inst.Data == nil {
			continue
		}
		track := trackSpec{
			Sample: inst.Sample, Offset: inst.Offset,
			Filtered: inst.Filtered, Mutation: inst.Mutation,
		}
		path := externalWAVPath(opts, track)
		if _, ok := written[path]; ok {
			continue
		}
		written[path] = struct{}{}
		targets = append(targets, wavTarget{path: path, sample: trimToLoop(*inst.Data)})
	}
	if !opts.Overwrite {
		for _, target := range targets {
			if _, err := os.Stat(target.path); err == nil {
				return fmt.Errorf("%w: sample %s already exists", ErrOutputExists, target.path)
			} else if !os.IsNotExist(err) {
				return err
			}
		}
	}
	if err := os.MkdirAll(opts.SampleDir, 0o755); err != nil {
		return err
	}
	for _, target := range targets {
		if err := wav.Write(target.path, target.sample, opts.WAVRate); err != nil {
			return err
		}
	}

	temp, err := os.CreateTemp("", "mmpzify-*.xml")
	if err != nil {
		return err
	}
	tempPath := temp.Name()
	_ = temp.Close()
	defer os.Remove(tempPath)

	writer, err := NewWriter(tempPath, opts.MaxXMLBytes)
	if err != nil {
		return err
	}
	if err := writer.Declaration(); err != nil {
		_ = writer.Close()
		return err
	}
	if err := writer.Doctype(); err != nil {
		_ = writer.Close()
		return err
	}
	if err := writeSchema12(writer, plan, opts, tracks, layout); err != nil {
		_ = writer.Close()
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}

	data, err := os.ReadFile(tempPath)
	if err != nil {
		return err
	}
	return WriteAtomic(opts.OutputPath, data)
}

func writeSchema12(writer *Writer, plan *tracker.Plan, opts ExportOptions, tracks []trackSpec, layout map[automationMapKey]automationSpec) error {
	if err := writer.OpenTag("lmms-project"); err != nil {
		return err
	}
	for _, attr := range []struct {
		name  string
		value string
	}{
		{"creator", "mmpzify"},
		{"creatorversion", schema12Creator},
		{"version", schema12Version},
		{"type", "song"},
	} {
		if err := writer.Attr(attr.name, attr.value); err != nil {
			return err
		}
	}

	tempoPoints := sortedTempoPoints(plan)
	if err := writer.OpenTag("head"); err != nil {
		return err
	}
	if len(tempoPoints) <= 1 {
		if err := writer.AttrFloat("bpm", headBPM(plan), 3); err != nil {
			return err
		}
	}
	if err := writer.AttrInt("timesig_numerator", 4); err != nil {
		return err
	}
	if err := writer.AttrInt("timesig_denominator", 4); err != nil {
		return err
	}
	if err := writer.AttrInt("mastervol", 100); err != nil {
		return err
	}
	if err := writer.AttrInt("masterpitch", 0); err != nil {
		return err
	}
	if len(tempoPoints) > 1 {
		if err := writer.OpenTag("bpm"); err != nil {
			return err
		}
		if err := writer.AttrInt("id", tempoObjectID); err != nil {
			return err
		}
		if err := writer.AttrFloat("value", tempoValue(tempoPoints[0]), 3); err != nil {
			return err
		}
		if err := writer.Attr("scale_type", "linear"); err != nil {
			return err
		}
		if err := writer.CloseTag(); err != nil {
			return err
		}
	}
	if err := writer.CloseTag(); err != nil {
		return err
	}

	if err := writer.OpenTag("song"); err != nil {
		return err
	}
	if err := writer.OpenTag("trackcontainer"); err != nil {
		return err
	}
	if err := writer.Attr("type", "song"); err != nil {
		return err
	}

	for _, track := range tracks {
		spec := layout[automationKey(track.Channel, track.Sample, track.Offset, track.Filtered, track.Mutation)]
		if err := writeInstrumentTrack(writer, plan, opts, track, spec); err != nil {
			return err
		}
		if err := writeAutomationTrack(writer, plan, track, spec.Amp, spec.AmpID, "amp"); err != nil {
			return err
		}
		if err := writeAutomationTrack(writer, plan, track, spec.Pan, spec.PanID, "pan"); err != nil {
			return err
		}
	}
	if len(tempoPoints) > 1 {
		if err := writeTempoTrack(writer, plan, tempoPoints); err != nil {
			return err
		}
	}

	if err := writer.CloseTag(); err != nil {
		return err
	}
	if err := writer.CloseTag(); err != nil {
		return err
	}
	return writer.CloseTag()
}

func writeInstrumentTrack(writer *Writer, plan *tracker.Plan, opts ExportOptions, track trackSpec, spec automationSpec) error {
	if err := writer.OpenTag("track"); err != nil {
		return err
	}
	for _, attr := range []struct {
		name  string
		value string
	}{
		{"type", "0"},
		{"name", track.Name},
		{"solo", "0"},
		{"muted", "0"},
	} {
		if err := writer.Attr(attr.name, attr.value); err != nil {
			return err
		}
	}
	if err := writer.OpenTag("instrumenttrack"); err != nil {
		return err
	}
	for _, attr := range []struct {
		name  string
		value int
	}{
		{"vol", 100},
		{"pan", 0},
		{"pitch", 0},
		{"pitchrange", 1},
		{"basenote", tracker.KeyOffset},
		{"usemasterpitch", 1},
	} {
		if err := writer.AttrInt(attr.name, attr.value); err != nil {
			return err
		}
	}
	if err := writePanModel(writer, spec); err != nil {
		return err
	}
	if err := writer.OpenTag("instrument"); err != nil {
		return err
	}
	if err := writer.Attr("name", "audiofileprocessor"); err != nil {
		return err
	}
	if err := writer.OpenTag("audiofileprocessor"); err != nil {
		return err
	}
	if err := writer.Attr("src", externalSource(opts, track)); err != nil {
		return err
	}
	looped, lframe := 0, 0.0
	if track.Data != nil {
		looped, lframe = loopParameters(trimToLoop(*track.Data))
	}
	if err := writer.AttrInt("reversed", 0); err != nil {
		return err
	}
	if err := writer.AttrInt("looped", looped); err != nil {
		return err
	}
	if err := writer.AttrInt("amp", 100); err != nil {
		return err
	}
	if err := writer.AttrInt("sframe", 0); err != nil {
		return err
	}
	if err := writer.AttrInt("eframe", 1); err != nil {
		return err
	}
	if err := writer.AttrFloat("lframe", lframe, 6); err != nil {
		return err
	}
	if err := writer.AttrInt("stutter", 0); err != nil {
		return err
	}
	if err := writer.AttrInt("interp", opts.Interp); err != nil {
		return err
	}
	if err := writeAmpModel(writer, spec); err != nil {
		return err
	}
	if err := writer.CloseTag(); err != nil {
		return err
	}
	if err := writer.CloseTag(); err != nil {
		return err
	}
	if err := writer.CloseTag(); err != nil {
		return err
	}
	if err := writer.OpenTag("pattern"); err != nil {
		return err
	}
	for _, attr := range []struct {
		name  string
		value string
	}{
		{"type", "1"},
		{"name", track.Name},
		{"pos", "0"},
		{"muted", "0"},
		{"steps", "16"},
	} {
		if err := writer.Attr(attr.name, attr.value); err != nil {
			return err
		}
	}
	notes := trackNotes(plan, track)
	for _, event := range notes {
		if err := writeNoteElement(writer, plan, event, spec.AmpID != 0, spec.PanID != 0); err != nil {
			return err
		}
	}
	if len(notes) > 0 && plan != nil {
		last := notes[len(notes)-1]
		if last.Tick+noteDuration(last) < plan.TotalTicks {
			if err := writeSilentNote(writer, plan.TotalTicks-1); err != nil {
				return err
			}
		}
	}
	if err := writer.CloseTag(); err != nil {
		return err
	}
	return writer.CloseTag()
}

func writeSilentNote(writer *Writer, pos int) error {
	if err := writer.OpenTag("note"); err != nil {
		return err
	}
	for _, attr := range []struct {
		name  string
		value int
	}{
		{"key", 0},
		{"vol", 0},
		{"pan", 0},
		{"len", 1},
		{"pos", pos},
	} {
		if err := writer.AttrInt(attr.name, attr.value); err != nil {
			return err
		}
	}
	return writer.CloseTag()
}

func headBPM(plan *tracker.Plan) float64 {
	if plan != nil && len(plan.Tempo) > 0 {
		return tempoValue(plan.Tempo[0])
	}
	return 125
}
