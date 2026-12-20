package s3m

import (
	"strings"
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func TestExtendedCommandMapping(t *testing.T) {
	cases := []struct {
		name          string
		command, info int
		effect, param int
	}{
		{"I tremor", 0x09, 0x37, tracker.EffectS3MTremor, 0x37},
		{"K vibrato+slide", 0x0B, 0x45, 0x6, 0x45},
		{"L porta+slide", 0x0C, 0x36, 0x5, 0x36},
		{"Q retrigger", 0x11, 0x25, tracker.EffectS3MRetrigger, 0x25},
		{"R tremolo", 0x12, 0x34, tracker.EffectS3MTremolo, 0x34},
		{"U fine vibrato", 0x15, 0x56, tracker.EffectS3MFineVibrato, 0x56},
	}
	rows := make([][]byte, 0, len(cases))
	for _, tt := range cases {
		rows = append(rows, cellBytes(0, 0, 0, 0, tt.command, tt.info, 0x80))
	}
	project, diagnostics, err := ParseBytes(patternFixture(t, packedRows(rows...)), "ext.s3m", Options{})
	if err != nil {
		t.Fatalf("ParseBytes() error = %v diagnostics = %+v", err, diagnostics)
	}
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %+v, want none", diagnostics)
	}
	for i, tt := range cases {
		cell := project.Patterns[0].Cells[i*2]
		if cell.Effect != tt.effect || cell.Param != tt.param {
			t.Fatalf("%s cmd %02X info %02X -> effect %02X param %02X, want %02X/%02X",
				tt.name, tt.command, tt.info, cell.Effect, cell.Param, tt.effect, tt.param)
		}
	}
}

func TestSpecialCommandMapping(t *testing.T) {
	cases := []struct {
		info          int
		effect, param int
	}{
		{0x10, 0xE, 0x30},
		{0x1F, 0xE, 0x31},
		{0x30, 0xE, 0x40},
		{0x33, 0xE, 0x43},
		{0x40, 0xE, 0x70},
		{0x42, 0xE, 0x72},
		{0x80, 0xE, 0x80},
		{0x8F, 0xE, 0x8F},
		{0xC0, 0, 0},
		{0xC5, 0xE, 0xC5},
		{0xD0, 0, 0},
		{0xD3, 0xE, 0xD3},
	}
	rows := make([][]byte, 0, len(cases))
	for _, tt := range cases {
		rows = append(rows, cellBytes(0, 0, 0, 0, 0x13, tt.info, 0x80))
	}
	project, diagnostics, err := ParseBytes(patternFixture(t, packedRows(rows...)), "special.s3m", Options{})
	if err != nil {
		t.Fatalf("ParseBytes() error = %v diagnostics = %+v", err, diagnostics)
	}
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %+v, want none", diagnostics)
	}
	for i, tt := range cases {
		cell := project.Patterns[0].Cells[i*2]
		if cell.Effect != tt.effect || cell.Param != tt.param {
			t.Fatalf("S%02X -> effect %02X param %02X, want %02X/%02X",
				tt.info, cell.Effect, cell.Param, tt.effect, tt.param)
		}
	}
}

func TestUnsupportedExtendedWarnings(t *testing.T) {
	cases := []struct {
		command, info int
		message       string
	}{
		{0x0D, 0x35, "S3M effect 0D is not supported"},
		{0x0E, 0x01, "S3M effect 0E is not supported"},
		{0x10, 0x01, "S3M effect 10 is not supported"},
		{0x16, 0x01, "S3M effect 16 is not supported"},
		{0x17, 0x01, "S3M effect 17 is not supported"},
		{0x19, 0x01, "S3M effect 19 is not supported"},
		{0x1A, 0x01, "S3M effect 1A is not supported"},
		{0x13, 0x20, "S3M effect S20 is not supported"},
		{0x13, 0x05, "S3M effect S05 is not supported"},
	}
	rows := make([][]byte, 0, len(cases))
	for _, tt := range cases {
		rows = append(rows, cellBytes(0, 0x40, 1, 32, tt.command, tt.info, 0xE0))
	}
	project, diagnostics, err := ParseBytes(patternFixture(t, packedRows(rows...)), "unsupported.s3m", Options{})
	if err != nil {
		t.Fatalf("ParseBytes() error = %v diagnostics = %+v", err, diagnostics)
	}
	unsupported := 0
	messages := make(map[string]bool)
	for _, d := range diagnostics {
		if d.Code != "W_EFFECT_UNSUPPORTED" {
			continue
		}
		unsupported++
		if d.Severity != diag.Warning {
			t.Fatalf("diagnostic = %+v, want warning", d)
		}
		messages[d.Message] = true
	}
	if unsupported != len(cases) {
		t.Fatalf("W_EFFECT_UNSUPPORTED count = %d, want %d; diagnostics = %+v", unsupported, len(cases), diagnostics)
	}
	for i, tt := range cases {
		if !messages[tt.message] {
			t.Fatalf("missing warning message %q in %+v", tt.message, diagnostics)
		}
		cell := project.Patterns[0].Cells[i*2]
		if cell.Note != 428 || cell.Instrument != 1 || !cell.VolumeSet || cell.Volume != 32 {
			t.Fatalf("row %d dropped note/instrument/volume: %+v", i, cell)
		}
		if cell.Effect != 0 || cell.Param != 0 {
			t.Fatalf("row %d kept unsupported effect: %+v", i, cell)
		}
	}

	strictProject, strictDiagnostics, strictErr := ParseBytes(patternFixture(t, packedRows(rows...)), "unsupported.s3m", Options{Strict: true})
	if strictErr == nil || strictProject != nil {
		t.Fatalf("strict project=%v err=%v, want nil/error", strictProject, strictErr)
	}
	for _, d := range strictDiagnostics {
		if d.Code == "W_EFFECT_UNSUPPORTED" && !strings.Contains(d.Message, "not supported") {
			t.Fatalf("strict diagnostic = %+v", d)
		}
	}
}
