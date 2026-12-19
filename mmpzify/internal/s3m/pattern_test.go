package s3m

import (
	"encoding/binary"
	"math"
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func appendPackedPattern(t *testing.T, data []byte, packed []byte) []byte {
	t.Helper()
	offset := len(data)
	payload := make([]byte, 2+len(packed))
	binary.LittleEndian.PutUint16(payload[0:2], uint16(len(payload)))
	copy(payload[2:], packed)
	data = append(data, payload...)
	binary.LittleEndian.PutUint16(data[0x64:0x66], uint16(offset/16))
	return data
}

func patternFixture(t *testing.T, packed []byte) []byte {
	t.Helper()
	return appendPackedPattern(t, cloneFixture(t), packed)
}

func appendSecondPattern(t *testing.T, packed []byte) []byte {
	t.Helper()
	data := cloneFixture(t)
	offset := len(data)
	payload := make([]byte, 2+len(packed))
	binary.LittleEndian.PutUint16(payload[0:2], uint16(len(payload)))
	copy(payload[2:], packed)
	data = append(data, payload...)
	binary.LittleEndian.PutUint16(data[0x24:0x26], 2)
	binary.LittleEndian.PutUint16(data[0x66:0x68], uint16(offset/16))
	return data
}

func packedRows(rows ...[]byte) []byte {
	out := make([]byte, 0, patternRows)
	for i := 0; i < patternRows; i++ {
		if i < len(rows) && rows[i] != nil {
			out = append(out, rows[i]...)
		}
		out = append(out, 0)
	}
	return out
}

func cellBytes(channel int, note, instrument, volume, command, info int, flags int) []byte {
	out := []byte{byte(channel&0x1F) | byte(flags&0xE0)}
	if flags&0x20 != 0 {
		out = append(out, byte(note), byte(instrument))
	}
	if flags&0x40 != 0 {
		out = append(out, byte(volume))
	}
	if flags&0x80 != 0 {
		out = append(out, byte(command), byte(info))
	}
	return out
}

func expectedPeriod(note int) int {
	octave := note >> 4
	semitone := note & 0x0F
	index := octave*12 + semitone
	period := int(math.Round(float64(tracker.ReferencePeriod) * math.Pow(2, float64(48-index)/12.0)))
	if period < 1 {
		period = 1
	}
	return period
}

func TestPackedPatternRows(t *testing.T) {
	packed := packedRows(
		cellBytes(0, 0x40, 1, 32, 0x01, 0x06, 0xE0),
		cellBytes(1, 0x44, 1, 0xFF, 0, 0, 0x20),
	)
	data := patternFixture(t, packed)
	project, diagnostics, err := ParseBytes(data, "pattern.s3m", Options{})
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("ParseBytes() error = %v diagnostics = %+v", err, diagnostics)
	}
	pattern := project.Patterns[0]
	if pattern.Rows != 64 || len(pattern.Cells) != 128 {
		t.Fatalf("pattern rows=%d cells=%d, want 64/128", pattern.Rows, len(pattern.Cells))
	}
	first := pattern.Cells[0]
	if first.Note != 428 || first.Instrument != 1 || first.Volume != 32 || !first.VolumeSet ||
		first.Effect != 0xF || first.Param != 0x06 {
		t.Fatalf("row 0 cell = %+v", first)
	}
	second := pattern.Cells[1*2+1]
	if second.Note != expectedPeriod(0x44) || second.Instrument != 1 ||
		second.VolumeSet || second.Effect != 0 || second.Param != 0 {
		t.Fatalf("row 1 channel 1 cell = %+v", second)
	}
	if pattern.Cells[2] != (tracker.Cell{}) {
		t.Fatalf("empty cell = %+v, want zero value", pattern.Cells[2])
	}

	t.Run("null pointer empty pattern", func(t *testing.T) {
		empty := cloneFixture(t)
		empty[0x64], empty[0x65] = 0, 0
		p, d, err := ParseBytes(empty, "empty.s3m", Options{})
		if err != nil || len(d) != 0 {
			t.Fatalf("ParseBytes() error = %v diagnostics = %+v", err, d)
		}
		if p.Patterns[0].Rows != 64 || len(p.Patterns[0].Cells) != 128 {
			t.Fatalf("empty pattern = %+v", p.Patterns[0])
		}
		for i, cell := range p.Patterns[0].Cells {
			if cell != (tracker.Cell{}) {
				t.Fatalf("empty pattern cell %d = %+v", i, cell)
			}
		}
	})
}

func TestPatternChannelMap(t *testing.T) {
	data := cloneFixture(t)
	for i := 0; i < 32; i++ {
		data[0x40+i] = 255
	}
	data[0x40] = 255 // inactive original 0
	data[0x41] = 0   // active original 1 -> compact 0
	data[0x42] = 9   // active original 2 -> compact 1
	packed := packedRows(
		cellBytes(0, 0x40, 1, 0, 0, 0, 0x20), // discarded
		cellBytes(1, 0x40, 1, 0, 0, 0, 0x20),
		cellBytes(2, 0x44, 1, 0, 0, 0, 0x20),
	)
	data = appendPackedPattern(t, data, packed)
	project, diagnostics, err := ParseBytes(data, "map.s3m", Options{})
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("ParseBytes() error = %v diagnostics = %+v", err, diagnostics)
	}
	if project.Channels != 2 || len(project.Patterns[0].Cells) != 128 {
		t.Fatalf("channels=%d cells=%d, want 2/128", project.Channels, len(project.Patterns[0].Cells))
	}
	if project.Patterns[0].Cells[1*2].Note != 428 {
		t.Fatalf("compact 0 cell = %+v, want original 1 note", project.Patterns[0].Cells[1*2])
	}
	if project.Patterns[0].Cells[2*2+1].Note != expectedPeriod(0x44) {
		t.Fatalf("compact 1 cell = %+v, want original 2 note", project.Patterns[0].Cells[2*2+1])
	}
}

func TestNoteToPeriod(t *testing.T) {
	notes := []int{0x40, 0x41, 0x50, 0x60, 0x35, 0x7B}
	rows := make([][]byte, 0, len(notes)+3)
	for _, note := range notes {
		rows = append(rows, cellBytes(0, note, 1, 0, 0, 0, 0x20))
	}
	rows = append(rows,
		cellBytes(0, 0x00, 1, 0, 0, 0, 0x20),
		cellBytes(0, 0x4C, 1, 0, 0, 0, 0x20),
		cellBytes(0, 0x80, 1, 0, 0, 0, 0x20),
	)
	data := patternFixture(t, packedRows(rows...))
	project, diagnostics, err := ParseBytes(data, "notes.s3m", Options{})
	if err != nil {
		t.Fatalf("ParseBytes() error = %v", err)
	}
	for i, note := range notes {
		cell := project.Patterns[0].Cells[i*2]
		if cell.Note != expectedPeriod(note) {
			t.Fatalf("note 0x%02X period = %d, want %d", note, cell.Note, expectedPeriod(note))
		}
	}
	if cell := project.Patterns[0].Cells[len(notes)*2]; cell.Note != 0 {
		t.Fatalf("zero note cell = %+v, want note 0", cell)
	}
	if cell := project.Patterns[0].Cells[(len(notes)+1)*2]; cell.Note != 0 {
		t.Fatalf("bad semitone cell = %+v, want note 0", cell)
	}
	if cell := project.Patterns[0].Cells[(len(notes)+2)*2]; cell.Note != 0 {
		t.Fatalf("bad octave cell = %+v, want note 0", cell)
	}
	bad := 0
	for _, d := range diagnostics {
		if d.Code == "W_BAD_S3M_NOTE" {
			bad++
		}
	}
	if bad != 2 {
		t.Fatalf("W_BAD_S3M_NOTE count = %d, want 2; diagnostics = %+v", bad, diagnostics)
	}
}

func TestCellVolumeAndInstrument(t *testing.T) {
	packed := packedRows(
		cellBytes(0, 0, 0, 0x20, 0, 0, 0x40),
		cellBytes(0, 0, 0, 0xFF, 0, 0, 0x40),
		cellBytes(0, 0, 0, 0x50, 0, 0, 0x40),
		cellBytes(0, 0x40, 2, 0, 0, 0, 0x20),
		cellBytes(0, 0x40, 0, 0, 0, 0, 0x20),
		cellBytes(0, 0x40, 1, 0, 0, 0, 0x20),
	)
	data := patternFixture(t, packed)
	project, diagnostics, err := ParseBytes(data, "cells.s3m", Options{})
	if err != nil {
		t.Fatalf("ParseBytes() error = %v", err)
	}
	cells := project.Patterns[0].Cells
	if cells[0].Volume != 32 || !cells[0].VolumeSet {
		t.Fatalf("volume 32 cell = %+v", cells[0])
	}
	if cells[2].VolumeSet {
		t.Fatalf("volume 255 cell = %+v, want VolumeSet=false", cells[2])
	}
	if cells[4].Volume != 64 || !cells[4].VolumeSet {
		t.Fatalf("volume 80 cell = %+v, want clamped 64", cells[4])
	}
	if cells[6].Instrument != 0 || cells[6].Note != 428 {
		t.Fatalf("instrument OOB cell = %+v, want instrument 0 note kept", cells[6])
	}
	if cells[8].Instrument != 0 || cells[8].Note != 428 {
		t.Fatalf("instrument 0 cell = %+v, want instrument 0 note kept", cells[8])
	}
	if cells[10].Instrument != 1 || cells[10].Note != 428 {
		t.Fatalf("instrument 1 cell = %+v", cells[10])
	}
	if findDiagnostic(diagnostics, "W_VOLUME_CLAMPED") == nil ||
		findDiagnostic(diagnostics, "W_S3M_INSTRUMENT_OOB") == nil {
		t.Fatalf("diagnostics = %+v, want volume and instrument warnings", diagnostics)
	}
}

func TestEffectMapping(t *testing.T) {
	type mappingCase struct {
		command, info int
		effect, param int
	}
	cases := []mappingCase{
		{0x01, 0x06, 0xF, 0x06},
		{0x02, 0x03, 0xB, 0x03},
		{0x03, 0x21, 0xD, 0x21},
		{0x04, 0x30, 0xA, 0x30},
		{0x05, 0x10, 0x2, 0x10},
		{0x06, 0x10, 0x1, 0x10},
		{0x07, 0x20, 0x3, 0x20},
		{0x08, 0x47, 0x4, 0x47},
		{0x0A, 0x37, 0x0, 0x37},
		{0x0F, 0x04, 0x9, 0x04},
		{0x14, 0x7D, 0xF, 0x7D},
		{0x18, 0x80, 0x8, 0xFF},
		{0x01, 0x00, 0, 0},
		{0x01, 0x20, 0, 0},
		{0x09, 0x07, 0, 0},
	}
	rows := make([][]byte, 0, len(cases))
	for _, tt := range cases {
		rows = append(rows, cellBytes(0, 0, 0, 0, tt.command, tt.info, 0x80))
	}
	data := patternFixture(t, packedRows(rows...))
	project, diagnostics, err := ParseBytes(data, "effects.s3m", Options{})
	if err != nil {
		t.Fatalf("ParseBytes() error = %v", err)
	}
	for i, tt := range cases {
		cell := project.Patterns[0].Cells[i*2]
		if cell.Effect != tt.effect || cell.Param != tt.param {
			t.Fatalf("case %d cmd %02X info %02X -> effect %02X param %02X, want %02X/%02X",
				i, tt.command, tt.info, cell.Effect, cell.Param, tt.effect, tt.param)
		}
	}
	unsupported := 0
	for _, d := range diagnostics {
		if d.Code == "W_EFFECT_UNSUPPORTED" {
			unsupported++
		}
	}
	if unsupported != 2 {
		t.Fatalf("W_EFFECT_UNSUPPORTED count = %d, want 2; diagnostics = %+v", unsupported, diagnostics)
	}
}

func TestBadPatternStream(t *testing.T) {
	tests := []struct {
		name  string
		build func() []byte
		code  string
	}{
		{
			name: "pointer out of bounds",
			build: func() []byte {
				data := cloneFixture(t)
				binary.LittleEndian.PutUint16(data[0x64:0x66], 1000)
				return data
			},
			code: "E_TRUNCATED_S3M",
		},
		{
			name: "packed length below two",
			build: func() []byte {
				data := patternFixture(t, packedRows())
				offset := int(binary.LittleEndian.Uint16(data[0x64:0x66])) * 16
				binary.LittleEndian.PutUint16(data[offset:], 1)
				return data
			},
			code: "E_TRUNCATED_S3M",
		},
		{
			name: "packed length past file",
			build: func() []byte {
				data := patternFixture(t, packedRows())
				offset := int(binary.LittleEndian.Uint16(data[0x64:0x66])) * 16
				binary.LittleEndian.PutUint16(data[offset:], 0xFFFF)
				return data
			},
			code: "E_TRUNCATED_S3M",
		},
		{
			name: "truncated field",
			build: func() []byte {
				return patternFixture(t, []byte{0x20, 0x40})
			},
			code: "E_BAD_S3M_PATTERN",
		},
		{
			name: "too few rows",
			build: func() []byte {
				return patternFixture(t, []byte{0x00})
			},
			code: "E_BAD_S3M_PATTERN",
		},
		{
			name: "trailing bytes after row 64",
			build: func() []byte {
				return patternFixture(t, append(packedRows(), 0x00))
			},
			code: "E_BAD_S3M_PATTERN",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			project, diagnostics, err := ParseBytes(tt.build(), "badpat.s3m", Options{})
			if err == nil || project != nil {
				t.Fatalf("ParseBytes() project=%v err=%v, want nil/error", project, err)
			}
			d := findDiagnostic(diagnostics, tt.code)
			if d == nil || d.Severity != diag.Error {
				t.Fatalf("diagnostics = %+v, want error %s", diagnostics, tt.code)
			}
		})
	}
}

func unreachablePatternFixture(t *testing.T) []byte {
	t.Helper()
	packed := packedRows(
		cellBytes(0, 0x4C, 1, 0, 0, 0, 0x20),
		cellBytes(0, 0x40, 2, 0, 0, 0, 0x20),
		cellBytes(0, 0, 0, 0x50, 0, 0, 0x40),
		cellBytes(0, 0, 0, 0, 0x09, 0x01, 0x80),
	)
	return appendSecondPattern(t, packed)
}

func TestS3MUnreachablePatternDiagnosticsSuppressed(t *testing.T) {
	data := unreachablePatternFixture(t)
	project, diagnostics, err := ParseBytes(data, "unreachable.s3m", Options{})
	if err != nil {
		t.Fatalf("ParseBytes() error = %v; diagnostics = %+v", err, diagnostics)
	}
	for _, code := range []string{"W_BAD_S3M_NOTE", "W_S3M_INSTRUMENT_OOB", "W_VOLUME_CLAMPED", "W_EFFECT_UNSUPPORTED"} {
		if findDiagnostic(diagnostics, code) != nil {
			t.Fatalf("diagnostics = %+v, want no %s for unreachable pattern", diagnostics, code)
		}
	}
	if len(project.Patterns) != 2 {
		t.Fatalf("patterns = %d, want 2 physical patterns", len(project.Patterns))
	}
	cells := project.Patterns[1].Cells
	if cells[0].Note != 0 {
		t.Fatalf("unreachable pattern cell row 0 = %+v, want Note 0", cells[0])
	}
	if cells[2].Note != 428 || cells[2].Instrument != 0 {
		t.Fatalf("unreachable pattern cell row 1 = %+v, want Note 428 Instrument 0", cells[2])
	}
	if cells[4].Volume != 64 || !cells[4].VolumeSet {
		t.Fatalf("unreachable pattern cell row 2 = %+v, want clamped Volume 64", cells[4])
	}
}

func TestS3MReachablePatternStillWarns(t *testing.T) {
	data := unreachablePatternFixture(t)
	data[0x60] = 1
	project, diagnostics, err := ParseBytes(data, "reachable.s3m", Options{})
	if err != nil || project == nil {
		t.Fatalf("ParseBytes() project=%v err=%v", project, err)
	}
	for _, code := range []string{"W_BAD_S3M_NOTE", "W_S3M_INSTRUMENT_OOB", "W_VOLUME_CLAMPED", "W_EFFECT_UNSUPPORTED"} {
		d := findDiagnostic(diagnostics, code)
		if d == nil || d.Severity != diag.Warning {
			t.Fatalf("diagnostics = %+v, want warning %s from reachable pattern", diagnostics, code)
		}
	}
}

func TestS3MWarnings(t *testing.T) {
	packed := packedRows(
		cellBytes(0, 0x4C, 1, 0, 0, 0, 0x20),
		cellBytes(0, 0x40, 2, 0, 0, 0, 0x20),
		cellBytes(0, 0, 0, 0x50, 0, 0, 0x40),
		cellBytes(0, 0, 0, 0, 0x09, 0x01, 0x80),
	)
	data := patternFixture(t, packed)
	project, diagnostics, err := ParseBytes(data, "warnings.s3m", Options{})
	if err != nil || project == nil {
		t.Fatalf("ParseBytes() project=%v err=%v", project, err)
	}
	for _, code := range []string{"W_BAD_S3M_NOTE", "W_S3M_INSTRUMENT_OOB", "W_VOLUME_CLAMPED", "W_EFFECT_UNSUPPORTED"} {
		d := findDiagnostic(diagnostics, code)
		if d == nil || d.Severity != diag.Warning {
			t.Fatalf("diagnostics = %+v, want warning %s", diagnostics, code)
		}
	}

	strictProject, strictDiagnostics, strictErr := ParseBytes(data, "warnings.s3m", Options{Strict: true})
	if strictErr == nil || strictProject != nil {
		t.Fatalf("strict project=%v err=%v, want nil/error", strictProject, strictErr)
	}
	if len(strictDiagnostics) == 0 {
		t.Fatal("strict diagnostics empty, want promoted warnings")
	}
	for _, d := range strictDiagnostics {
		if d.Code == "W_BAD_S3M_NOTE" || d.Code == "W_S3M_INSTRUMENT_OOB" ||
			d.Code == "W_VOLUME_CLAMPED" || d.Code == "W_EFFECT_UNSUPPORTED" {
			if d.Severity != diag.Error {
				t.Fatalf("promoted diagnostic = %+v, want Error severity", d)
			}
		}
	}
}
