package s3m

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func fixturePath() string {
	return filepath.Join("..", "..", "..", "testdata", "s3m", "one_sample.s3m")
}

func readFixture(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile(fixturePath())
	if err != nil {
		t.Fatalf("ReadFile(fixture) error = %v", err)
	}
	return data
}

func cloneFixture(t *testing.T) []byte {
	t.Helper()
	return append([]byte(nil), readFixture(t)...)
}

func findDiagnostic(diagnostics []diag.Diagnostic, code string) *diag.Diagnostic {
	for i := range diagnostics {
		if diagnostics[i].Code == code {
			return &diagnostics[i]
		}
	}
	return nil
}

func TestDetectS3M(t *testing.T) {
	data := readFixture(t)
	if !Detect(data) {
		t.Fatal("Detect(fixture) = false, want true")
	}
	if Detect(data[:0x2C]) {
		t.Fatal("Detect(short) = true, want false")
	}
	bad := cloneFixture(t)
	copy(bad[signatureOffset:signatureOffset+4], "NOPE")
	if Detect(bad) {
		t.Fatal("Detect(bad signature) = true, want false")
	}
}

func TestHeaderFields(t *testing.T) {
	data := readFixture(t)
	project, diagnostics, err := ParseBytes(data, "fixture.s3m", Options{})
	if err != nil {
		t.Fatalf("ParseBytes() error = %v; diagnostics = %+v", err, diagnostics)
	}
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %+v, want none", diagnostics)
	}
	if project.Format != tracker.FormatS3M {
		t.Fatalf("Format = %q, want s3m", project.Format)
	}
	if project.Title != "One Sample S3M" {
		t.Fatalf("Title = %q", project.Title)
	}
	if project.Channels != 2 || project.SongLength != 1 || project.Restart != 0 {
		t.Fatalf("channels/song/restart = %d/%d/%d", project.Channels, project.SongLength, project.Restart)
	}
	if len(project.Orders) != 1 || project.Orders[0] != 0 {
		t.Fatalf("Orders = %v, want [0]", project.Orders)
	}
	if len(project.Patterns) != 1 {
		t.Fatalf("len(Patterns) = %d, want 1", len(project.Patterns))
	}
	if len(project.Samples) != 2 {
		t.Fatalf("len(Samples) = %d, want 2", len(project.Samples))
	}
	wantMeta := map[string]string{
		"magic": "SCRM", "tracker_version": "1320", "initial_speed": "6",
		"initial_tempo": "125", "global_volume": "64", "sample_type": "2",
		"speed": "6", "tempo": "125",
	}
	for key, want := range wantMeta {
		if got := project.Metadata[key]; got != want {
			t.Fatalf("Metadata[%q] = %q, want %q", key, got, want)
		}
	}
	if project.SourcePath != "fixture.s3m" || project.SourceSHA256 != "" {
		t.Fatalf("source fields = %q / %q", project.SourcePath, project.SourceSHA256)
	}

	fromFile, diagnostics, err := ParseFile(fixturePath(), Options{})
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("ParseFile() error = %v diagnostics = %+v", err, diagnostics)
	}
	sum := sha256.Sum256(data)
	if fromFile.SourceSHA256 != hex.EncodeToString(sum[:]) {
		t.Fatalf("SourceSHA256 = %q, want %q", fromFile.SourceSHA256, hex.EncodeToString(sum[:]))
	}
	if fromFile.SourcePath != fixturePath() {
		t.Fatalf("SourcePath = %q, want %q", fromFile.SourcePath, fixturePath())
	}
}

func TestOrderTrim(t *testing.T) {
	data := cloneFixture(t)
	// orderCount=3, orders [0, 0xFE, 0xFF], first 0xFF cuts SongLength to 2.
	data[0x20] = 3
	data[0x21] = 0
	data[0x60] = 0
	data[0x61] = 0xFE
	data[0x62] = 0xFF
	// Instrument/pattern pointer tables shift by one byte.
	copy(data[0x63:0x67], readFixture(t)[0x62:0x66])
	project, diagnostics, err := ParseBytes(data, "orders.s3m", Options{})
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("ParseBytes() error = %v diagnostics = %+v", err, diagnostics)
	}
	if project.SongLength != 2 {
		t.Fatalf("SongLength = %d, want 2", project.SongLength)
	}
	if len(project.Orders) != 2 || project.Orders[0] != 0 || project.Orders[1] != 0xFE {
		t.Fatalf("Orders = %v, want [0 254]", project.Orders)
	}
}

func TestChannelSelection(t *testing.T) {
	data := cloneFixture(t)
	for i := range data[0x40:0x60] {
		data[0x40+i] = 255
	}
	data[0x40] = 0
	data[0x41] = 7
	data[0x42] = 8
	data[0x43] = 15
	data[0x44] = 16
	data[0x45] = 127
	data[0x46] = 130
	project, diagnostics, err := ParseBytes(data, "channels.s3m", Options{})
	if err != nil {
		t.Fatalf("ParseBytes() error = %v", err)
	}
	if project.Channels != 4 {
		t.Fatalf("Channels = %d, want 4", project.Channels)
	}
	if len(diagnostics) != 2 {
		t.Fatalf("diagnostics = %+v, want two channel warnings", diagnostics)
	}
	for _, diagnostic := range diagnostics {
		if diagnostic.Code != "W_UNSUPPORTED_S3M_CHANNEL" || diagnostic.Severity != diag.Warning {
			t.Fatalf("diagnostic = %+v, want W_UNSUPPORTED_S3M_CHANNEL warning", diagnostic)
		}
	}

	noChannels := cloneFixture(t)
	for i := range noChannels[0x40:0x60] {
		noChannels[0x40+i] = 255
	}
	_, diagnostics, err = ParseBytes(noChannels, "none.s3m", Options{})
	if err == nil {
		t.Fatal("ParseBytes(no channels) error = nil, want error")
	}
	if diagnostic := findDiagnostic(diagnostics, "E_BAD_S3M_HEADER"); diagnostic == nil || diagnostic.Severity != diag.Error {
		t.Fatalf("diagnostics = %+v, want E_BAD_S3M_HEADER", diagnostics)
	}
}

func TestChannelPanFromSettings(t *testing.T) {
	base, diagnostics, err := ParseBytes(readFixture(t), "fixture.s3m", Options{})
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("ParseBytes() error = %v diagnostics = %+v", err, diagnostics)
	}
	if len(base.ChannelPan) != 2 || base.ChannelPan[0] != -100 || base.ChannelPan[1] != 100 {
		t.Fatalf("ChannelPan = %v, want [-100 100]", base.ChannelPan)
	}

	data := cloneFixture(t)
	for i := range data[0x40:0x60] {
		data[0x40+i] = 255
	}
	data[0x40] = 0
	data[0x41] = 7
	data[0x42] = 8
	data[0x43] = 15
	project, diagnostics, err := ParseBytes(data, "pan.s3m", Options{})
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("ParseBytes() error = %v diagnostics = %+v", err, diagnostics)
	}
	if project.Channels != 4 {
		t.Fatalf("Channels = %d, want 4", project.Channels)
	}
	want := []int{-100, -100, 100, 100}
	if len(project.ChannelPan) != len(want) {
		t.Fatalf("ChannelPan = %v, want %v", project.ChannelPan, want)
	}
	for i := range want {
		if project.ChannelPan[i] != want[i] {
			t.Fatalf("ChannelPan = %v, want %v", project.ChannelPan, want)
		}
	}
}

func TestHeaderErrors(t *testing.T) {
	tests := []struct {
		name   string
		modify func([]byte) []byte
		code   string
	}{
		{
			name: "truncated header",
			modify: func(b []byte) []byte {
				return b[:0x40]
			},
			code: "E_TRUNCATED_S3M",
		},
		{
			name: "short before signature window",
			modify: func(b []byte) []byte {
				return b[:0x20]
			},
			code: "E_TRUNCATED_S3M",
		},
		{
			name: "bad sig1",
			modify: func(b []byte) []byte {
				b[0x1C] = 0
				return b
			},
			code: "E_BAD_S3M_HEADER",
		},
		{
			name: "bad type",
			modify: func(b []byte) []byte {
				b[0x1D] = 0x11
				return b
			},
			code: "E_BAD_S3M_HEADER",
		},
		{
			name: "missing SCRM",
			modify: func(b []byte) []byte {
				copy(b[signatureOffset:signatureOffset+4], "NOPE")
				return b
			},
			code: "E_BAD_S3M_HEADER",
		},
		{
			name: "bad sample type",
			modify: func(b []byte) []byte {
				b[0x2A] = 0
				return b
			},
			code: "E_BAD_S3M_HEADER",
		},
		{
			name: "zero orders",
			modify: func(b []byte) []byte {
				b[0x20], b[0x21] = 0, 0
				return b
			},
			code: "E_BAD_S3M_HEADER",
		},
		{
			name: "too many orders",
			modify: func(b []byte) []byte {
				b[0x20], b[0x21] = 0x01, 0x04 // 1025
				return b
			},
			code: "E_BAD_S3M_HEADER",
		},
		{
			name: "too many instruments",
			modify: func(b []byte) []byte {
				b[0x22], b[0x23] = 0x00, 0x01 // 256
				return b
			},
			code: "E_BAD_S3M_HEADER",
		},
		{
			name: "zero patterns",
			modify: func(b []byte) []byte {
				b[0x24], b[0x25] = 0, 0
				return b
			},
			code: "E_BAD_S3M_HEADER",
		},
		{
			name: "too many patterns",
			modify: func(b []byte) []byte {
				b[0x24], b[0x25] = 0x01, 0x04 // 1025
				return b
			},
			code: "E_BAD_S3M_HEADER",
		},
		{
			name: "table overrun",
			modify: func(b []byte) []byte {
				b[0x24], b[0x25] = 0x00, 0x04 // 1024 patterns on 1024-byte file
				return b
			},
			code: "E_TRUNCATED_S3M",
		},
		{
			name: "first order is end marker",
			modify: func(b []byte) []byte {
				b[0x60] = 0xFF
				return b
			},
			code: "E_BAD_S3M_HEADER",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := tt.modify(cloneFixture(t))
			project, diagnostics, err := ParseBytes(data, "bad.s3m", Options{})
			if err == nil {
				t.Fatalf("ParseBytes() error = nil, project = %+v", project)
			}
			if project != nil {
				t.Fatalf("project = %+v, want nil on error", project)
			}
			diagnostic := findDiagnostic(diagnostics, tt.code)
			if diagnostic == nil || diagnostic.Severity != diag.Error {
				t.Fatalf("diagnostics = %+v, want error %s", diagnostics, tt.code)
			}
		})
	}
}

func TestHeaderStrict(t *testing.T) {
	data := cloneFixture(t)
	for i := range data[0x40:0x60] {
		data[0x40+i] = 255
	}
	data[0x40] = 0
	data[0x41] = 16

	project, diagnostics, err := ParseBytes(data, "warn.s3m", Options{})
	if err != nil || project == nil || len(diagnostics) != 1 {
		t.Fatalf("non-strict: project=%v diagnostics=%+v err=%v", project, diagnostics, err)
	}
	if diagnostics[0].Code != "W_UNSUPPORTED_S3M_CHANNEL" || diagnostics[0].Severity != diag.Warning {
		t.Fatalf("diagnostic = %+v", diagnostics[0])
	}

	project, diagnostics, err = ParseBytes(data, "warn.s3m", Options{Strict: true})
	if err == nil || project != nil {
		t.Fatalf("strict: project=%v err=%v, want nil project and error", project, err)
	}
	if len(diagnostics) != 1 || diagnostics[0].Severity != diag.Error {
		t.Fatalf("strict diagnostics = %+v, want promoted error", diagnostics)
	}
	if !strings.Contains(err.Error(), "W_UNSUPPORTED_S3M_CHANNEL") {
		t.Fatalf("strict error = %q, want code", err)
	}
}
