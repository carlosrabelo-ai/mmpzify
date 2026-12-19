package mod

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func TestHeaderOffsets(t *testing.T) {
	project, diagnostics, err := ParseBytes(testHeader(), "fixture.mod", Options{})
	if err != nil {
		t.Fatalf("ParseBytes() error = %v", err)
	}
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %v, want none", diagnostics)
	}
	if project.Format != tracker.FormatMOD {
		t.Fatalf("format = %q, want %q", project.Format, tracker.FormatMOD)
	}
	if project.SourcePath != "fixture.mod" {
		t.Fatalf("source path = %q, want fixture.mod", project.SourcePath)
	}
	if project.Title != "Test Title" {
		t.Fatalf("title = %q, want Test Title", project.Title)
	}
	if project.Channels != 4 {
		t.Fatalf("channels = %d, want 4", project.Channels)
	}
	if project.SongLength != 3 {
		t.Fatalf("song length = %d, want 3", project.SongLength)
	}
	if project.Restart != 127 {
		t.Fatalf("restart = %d, want 127", project.Restart)
	}
	if got, want := project.Orders, []int{0, 1, 2}; !reflect.DeepEqual(got, want) {
		t.Fatalf("orders = %v, want %v", got, want)
	}
	if project.Metadata["magic"] != "M.K." {
		t.Fatalf("magic = %q, want M.K.", project.Metadata["magic"])
	}
	if len(project.Samples) != 32 {
		t.Fatalf("samples length = %d, want 32", len(project.Samples))
	}
}

func TestSampleHeaders(t *testing.T) {
	data := testHeader()
	header := data[sampleHeaderBase:]
	copy(header[0:22], "bass")
	binary.BigEndian.PutUint16(header[0x16:], 256)
	header[0x18] = 0x0F
	header[0x19] = 64
	binary.BigEndian.PutUint16(header[0x1A:], 8)
	binary.BigEndian.PutUint16(header[0x1C:], 16)

	project, diagnostics, err := ParseBytes(data, "fixture.mod", Options{})
	if err != nil {
		t.Fatalf("ParseBytes() error = %v", err)
	}
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %v, want none", diagnostics)
	}

	sample := project.Samples[1]
	if sample.Index != 1 {
		t.Fatalf("index = %d, want 1", sample.Index)
	}
	if sample.Name != "bass" {
		t.Fatalf("name = %q, want bass", sample.Name)
	}
	if sample.Length != 512 {
		t.Fatalf("length = %d, want 512", sample.Length)
	}
	if len(sample.PCM) != 512 {
		t.Fatalf("PCM length = %d, want 512", len(sample.PCM))
	}
	if sample.BitDepth != 8 {
		t.Fatalf("bit depth = %d, want 8", sample.BitDepth)
	}
	if sample.Channels != 1 {
		t.Fatalf("channels = %d, want 1", sample.Channels)
	}
	if sample.Rate != 8287 {
		t.Fatalf("rate = %d, want 8287", sample.Rate)
	}
	if sample.LoopStart != 16 {
		t.Fatalf("loop start = %d, want 16", sample.LoopStart)
	}
	if sample.LoopLength != 32 {
		t.Fatalf("loop length = %d, want 32", sample.LoopLength)
	}
	if !sample.LoopEnabled {
		t.Fatal("loop enabled = false, want true")
	}
	if sample.Volume != 64 {
		t.Fatalf("volume = %d, want 64", sample.Volume)
	}
	if sample.Finetune != -1 {
		t.Fatalf("finetune = %d, want -1", sample.Finetune)
	}
}

func TestSourceSHA256(t *testing.T) {
	data := testHeader()
	path := filepath.Join(t.TempDir(), "fixture.mod")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	project, diagnostics, err := ParseFile(path, Options{})
	if err != nil {
		t.Fatalf("ParseFile() error = %v", err)
	}
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %v, want none", diagnostics)
	}
	if project.SourcePath != path {
		t.Fatalf("source path = %q, want %q", project.SourcePath, path)
	}

	sum := sha256.Sum256(data)
	if got, want := project.SourceSHA256, hex.EncodeToString(sum[:]); got != want {
		t.Fatalf("source SHA-256 = %q, want %q", got, want)
	}
}

func TestEmptyAndTooShort(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		code string
	}{
		{name: "empty", data: nil, code: "E_EMPTY"},
		{name: "too short", data: make([]byte, headerSize-1), code: "E_TOO_SHORT"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			project, diagnostics, err := ParseBytes(tt.data, "fixture.mod", Options{})
			if err == nil {
				t.Fatal("ParseBytes() error = nil, want error")
			}
			if project != nil {
				t.Fatalf("project = %v, want nil", project)
			}
			if !hasDiagnostic(diagnostics, tt.code) {
				t.Fatalf("diagnostics = %v, want %s", diagnostics, tt.code)
			}
		})
	}
}

func TestSongLengthValidation(t *testing.T) {
	for _, length := range []byte{0, 129} {
		t.Run(strconv.Itoa(int(length)), func(t *testing.T) {
			data := testHeader()
			data[songLengthOffset] = length

			project, diagnostics, err := ParseBytes(data, "fixture.mod", Options{})
			if err == nil {
				t.Fatal("ParseBytes() error = nil, want error")
			}
			if project != nil {
				t.Fatalf("project = %v, want nil", project)
			}
			if !hasDiagnostic(diagnostics, "E_BAD_SONG_LENGTH") {
				t.Fatalf("diagnostics = %v, want E_BAD_SONG_LENGTH", diagnostics)
			}
		})
	}
}

func TestInputTooLarge(t *testing.T) {
	project, diagnostics, err := ParseBytes(make([]byte, 5), "fixture.mod", Options{MaxFileSize: 4})
	if err == nil {
		t.Fatal("ParseBytes() error = nil, want error")
	}
	if project != nil {
		t.Fatalf("project = %v, want nil", project)
	}
	if !hasDiagnostic(diagnostics, "E_INPUT_TOO_LARGE") {
		t.Fatalf("diagnostics = %v, want E_INPUT_TOO_LARGE", diagnostics)
	}
}

func TestVolumeAndLoopClamp(t *testing.T) {
	tests := []struct {
		name        string
		lengthWords uint16
		volume      byte
		loopStart   uint16
		loopLength  uint16
		wantLength  int
		wantEnabled bool
	}{
		{
			name:        "loop overflow clamps",
			lengthWords: 2,
			volume:      99,
			loopStart:   0,
			loopLength:  4,
			wantLength:  4,
			wantEnabled: true,
		},
		{
			name:        "loop start past end disables",
			lengthWords: 2,
			volume:      64,
			loopStart:   8,
			loopLength:  4,
			wantLength:  0,
			wantEnabled: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := testHeader()
			header := data[sampleHeaderBase:]
			binary.BigEndian.PutUint16(header[0x16:], tt.lengthWords)
			header[0x19] = tt.volume
			binary.BigEndian.PutUint16(header[0x1A:], tt.loopStart)
			binary.BigEndian.PutUint16(header[0x1C:], tt.loopLength)

			project, diagnostics, err := ParseBytes(data, "fixture.mod", Options{})
			if err != nil {
				t.Fatalf("ParseBytes() error = %v", err)
			}
			sample := project.Samples[1]
			if sample.Volume != 64 {
				t.Fatalf("volume = %d, want 64", sample.Volume)
			}
			if sample.LoopLength != tt.wantLength {
				t.Fatalf("loop length = %d, want %d", sample.LoopLength, tt.wantLength)
			}
			if sample.LoopEnabled != tt.wantEnabled {
				t.Fatalf("loop enabled = %t, want %t", sample.LoopEnabled, tt.wantEnabled)
			}
			if tt.volume > 64 {
				diagnostic, ok := findDiagnostic(diagnostics, "W_VOLUME_CLAMPED")
				if !ok {
					t.Fatalf("diagnostics = %v, want W_VOLUME_CLAMPED", diagnostics)
				}
				if diagnostic.Severity != diag.Warning {
					t.Fatalf("W_VOLUME_CLAMPED severity = %v, want Warning", diagnostic.Severity)
				}
			}
			if !hasDiagnostic(diagnostics, "W_LOOP_CLAMPED") {
				t.Fatalf("diagnostics = %v, want W_LOOP_CLAMPED", diagnostics)
			}
		})
	}
}

func TestStrictPromotion(t *testing.T) {
	t.Run("sample warnings", func(t *testing.T) {
		project, diagnostics, err := ParseBytes(clampHeader(), "fixture.mod", Options{Strict: true})
		if err == nil {
			t.Fatal("ParseBytes() error = nil, want error")
		}
		if project != nil {
			t.Fatalf("project = %v, want nil", project)
		}
		for _, code := range []string{"W_VOLUME_CLAMPED", "W_LOOP_CLAMPED"} {
			diagnostic, ok := findDiagnostic(diagnostics, code)
			if !ok {
				t.Fatalf("diagnostics = %v, want %s", diagnostics, code)
			}
			if diagnostic.Severity != diag.Error {
				t.Fatalf("%s severity = %v, want Error", code, diagnostic.Severity)
			}
		}
	})

	t.Run("clean header", func(t *testing.T) {
		project, diagnostics, err := ParseBytes(testHeader(), "fixture.mod", Options{Strict: true})
		if err != nil {
			t.Fatalf("ParseBytes() error = %v, want nil", err)
		}
		if project == nil {
			t.Fatal("project = nil, want non-nil")
		}
		if len(diagnostics) != 0 {
			t.Fatalf("diagnostics = %v, want none", diagnostics)
		}
	})
}

func clampHeader() []byte {
	data := testHeader()
	header := data[sampleHeaderBase:]
	binary.BigEndian.PutUint16(header[0x16:], 2)
	header[0x19] = 99
	binary.BigEndian.PutUint16(header[0x1A:], 0)
	binary.BigEndian.PutUint16(header[0x1C:], 4)
	return data
}

func findDiagnostic(diagnostics []diag.Diagnostic, code string) (diag.Diagnostic, bool) {
	for _, diagnostic := range diagnostics {
		if diagnostic.Code == code {
			return diagnostic, true
		}
	}
	return diag.Diagnostic{}, false
}

func testHeader() []byte {
	return testHeaderChannels("M.K.", 4)
}

func testHeaderChannels(magic string, channels int) []byte {
	data := make([]byte, headerSize+3*64*channels*4+512)
	copy(data[0:20], "Test Title")

	header := data[sampleHeaderBase:]
	binary.BigEndian.PutUint16(header[0x16:], 256)
	header[0x19] = 64
	binary.BigEndian.PutUint16(header[0x1A:], 0)
	binary.BigEndian.PutUint16(header[0x1C:], 256)

	data[songLengthOffset] = 3
	data[restartOffset] = 127
	copy(data[orderTableOffset:], []byte{0, 1, 2})
	copy(data[magicOffset:], magic)
	return data
}

func hasDiagnostic(diagnostics []diag.Diagnostic, code string) bool {
	for _, diagnostic := range diagnostics {
		if diagnostic.Code == code {
			return true
		}
	}
	return false
}
