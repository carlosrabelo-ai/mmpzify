package lmms

import (
	"errors"
	"os"
	"strconv"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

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
	if err := writeSchema12(writer, plan, opts); err != nil {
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

func writeSchema12(writer *Writer, plan *tracker.Plan, opts ExportOptions) error {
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

	if err := writer.OpenTag("head"); err != nil {
		return err
	}
	if err := writer.AttrFloat("bpm", headBPM(plan), 3); err != nil {
		return err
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

	channels := 0
	if plan != nil && plan.Project != nil {
		channels = plan.Project.Channels
	}
	for channel := 0; channel < channels; channel++ {
		name := "CH" + strconv.Itoa(channel+1)
		if err := writePlaceholderTrack(writer, name, opts.Interp); err != nil {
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

func writePlaceholderTrack(writer *Writer, name string, interp int) error {
	if err := writer.OpenTag("track"); err != nil {
		return err
	}
	for _, attr := range []struct {
		name  string
		value string
	}{
		{"type", "0"},
		{"name", name},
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
	if err := writer.OpenTag("instrument"); err != nil {
		return err
	}
	if err := writer.Attr("name", "audiofileprocessor"); err != nil {
		return err
	}
	if err := writer.OpenTag("audiofileprocessor"); err != nil {
		return err
	}
	for _, attr := range []struct {
		name  string
		value int
	}{
		{"reversed", 0},
		{"looped", 0},
		{"amp", 100},
		{"sframe", 0},
		{"eframe", 1},
		{"lframe", 0},
		{"stutter", 0},
		{"interp", interp},
	} {
		if err := writer.AttrInt(attr.name, attr.value); err != nil {
			return err
		}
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
		{"name", name},
		{"pos", "0"},
		{"muted", "0"},
		{"steps", "16"},
	} {
		if err := writer.Attr(attr.name, attr.value); err != nil {
			return err
		}
	}
	if err := writer.CloseTag(); err != nil {
		return err
	}
	return writer.CloseTag()
}

func headBPM(plan *tracker.Plan) float64 {
	if plan != nil && len(plan.Tempo) > 0 {
		return plan.Tempo[0].BPMLmms
	}
	return 125
}
