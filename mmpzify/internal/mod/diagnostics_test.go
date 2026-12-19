package mod

import (
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
)

func TestDiagnosticCodesAndOffsets(t *testing.T) {
	badInventory := func(mutate func([]byte)) []byte {
		data := testHeader()
		mutate(data)
		return data
	}

	empty := []byte(nil)
	tooShort := make([]byte, headerSize-1)
	tooLarge := make([]byte, 5)
	badMagic := badInventory(func(data []byte) { copy(data[magicOffset:], "ZZZZ") })
	unsupported := badInventory(func(data []byte) { copy(data[magicOffset:], "FLT8") })
	nonPrintable := badInventory(func(data []byte) { copy(data[magicOffset:], []byte{0, 0, 0, 0}) })
	badSongLength := badInventory(func(data []byte) { data[songLengthOffset] = 0 })

	tests := []struct {
		name     string
		data     []byte
		opts     Options
		code     string
		offset   int
		severity diag.Severity
	}{
		{name: "empty", data: empty, code: "E_EMPTY", offset: 0, severity: diag.Error},
		{name: "too short", data: tooShort, code: "E_TOO_SHORT", offset: 0, severity: diag.Error},
		{name: "too large", data: tooLarge, opts: Options{MaxFileSize: 4}, code: "E_INPUT_TOO_LARGE", offset: 0, severity: diag.Error},
		{name: "bad channels", data: testHeader(), opts: Options{AssumeChannels: 33}, code: "E_BAD_CHANNELS", offset: 0, severity: diag.Error},
		{name: "bad magic", data: badMagic, code: "E_BAD_MAGIC", offset: magicOffset, severity: diag.Error},
		{name: "unsupported layout", data: unsupported, code: "E_UNSUPPORTED_LAYOUT", offset: magicOffset, severity: diag.Error},
		{name: "non-printable layout", data: nonPrintable, code: "E_UNSUPPORTED_LAYOUT", offset: magicOffset, severity: diag.Error},
		{name: "bad song length", data: badSongLength, code: "E_BAD_SONG_LENGTH", offset: songLengthOffset, severity: diag.Error},
		{name: "volume clamp", data: clampHeader(), code: "W_VOLUME_CLAMPED", offset: sampleHeaderBase + 0x19, severity: diag.Warning},
		{name: "loop clamp", data: clampHeader(), code: "W_LOOP_CLAMPED", offset: sampleHeaderBase + 0x1C, severity: diag.Warning},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, diagnostics, err := ParseBytes(tt.data, "fixture.mod", tt.opts)
			if tt.severity == diag.Error && err == nil {
				t.Fatal("ParseBytes() error = nil, want error")
			}
			if tt.severity == diag.Warning && err != nil {
				t.Fatalf("ParseBytes() error = %v, want nil", err)
			}

			diagnostic, ok := findDiagnostic(diagnostics, tt.code)
			if !ok {
				t.Fatalf("diagnostics = %v, want %s", diagnostics, tt.code)
			}
			if diagnostic.Severity != tt.severity {
				t.Fatalf("severity = %v, want %v", diagnostic.Severity, tt.severity)
			}
			if diagnostic.Context.ByteOffset != tt.offset {
				t.Fatalf("offset = %d, want %d", diagnostic.Context.ByteOffset, tt.offset)
			}
		})
	}
}
