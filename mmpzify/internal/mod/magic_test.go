package mod

import (
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
)

func TestKnownMagics(t *testing.T) {
	tests := []struct {
		magic    string
		channels int
	}{
		{"M.K.", 4},
		{"M!K!", 4},
		{"M&K!", 4},
		{"N.T.", 4},
		{"4CHN", 4},
		{"FLT4", 4},
		{"6CHN", 6},
		{"8CHN", 8},
		{"CD81", 8},
		{"OKTA", 8},
		{"OCTA", 8},
		{"TDZ1", 1},
		{"TDZ2", 2},
		{"TDZ3", 3},
	}

	for _, tt := range tests {
		t.Run(tt.magic, func(t *testing.T) {
			channels, diagnostics, err := detectChannels([]byte(tt.magic), Options{})
			if err != nil {
				t.Fatalf("detectChannels(%q) error = %v", tt.magic, err)
			}
			if channels != tt.channels {
				t.Fatalf("channels = %d, want %d", channels, tt.channels)
			}
			if len(diagnostics) != 0 {
				t.Fatalf("diagnostics = %v, want none", diagnostics)
			}
		})
	}
}

func TestXCHNFamily(t *testing.T) {
	tests := []struct {
		magic    string
		channels int
	}{
		{"1CHN", 1},
		{"2CHN", 2},
		{"3CHN", 3},
		{"4CHN", 4},
		{"5CHN", 5},
		{"6CHN", 6},
		{"7CHN", 7},
		{"8CHN", 8},
		{"9CHN", 9},
		{"10CH", 10},
		{"10CN", 10},
		{"24CH", 24},
		{"32CH", 32},
		{"32CN", 32},
	}

	for _, tt := range tests {
		t.Run(tt.magic, func(t *testing.T) {
			channels, diagnostics, err := detectChannels([]byte(tt.magic), Options{})
			if err != nil {
				t.Fatalf("detectChannels(%q) error = %v", tt.magic, err)
			}
			if channels != tt.channels {
				t.Fatalf("channels = %d, want %d", channels, tt.channels)
			}
			if len(diagnostics) != 0 {
				t.Fatalf("diagnostics = %v, want none", diagnostics)
			}
		})
	}
}

func TestAssumeChannelsLimit(t *testing.T) {
	tests := []struct {
		name     string
		magic    string
		assume   int
		channels int
		code     string
	}{
		{name: "zero falls back", magic: "M.K.", assume: 0, channels: 4},
		{name: "minimum", magic: "M.K.", assume: 1, channels: 1},
		{name: "maximum", magic: "M.K.", assume: 32, channels: 32},
		{name: "below minimum", magic: "M.K.", assume: -1, code: "E_BAD_CHANNELS"},
		{name: "above maximum", magic: "M.K.", assume: 33, code: "E_BAD_CHANNELS"},
		{name: "unknown magic override", magic: "ZZZZ", assume: 8, channels: 8},
		{name: "FLT8 override", magic: "FLT8", assume: 8, channels: 8},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			channels, diagnostics, err := detectChannels([]byte(tt.magic), Options{AssumeChannels: tt.assume})
			if tt.code == "" {
				if err != nil {
					t.Fatalf("detectChannels() error = %v", err)
				}
				if channels != tt.channels {
					t.Fatalf("channels = %d, want %d", channels, tt.channels)
				}
				if len(diagnostics) != 0 {
					t.Fatalf("diagnostics = %v, want none", diagnostics)
				}
				return
			}

			if err == nil {
				t.Fatal("detectChannels() error = nil, want error")
			}
			if channels != 0 {
				t.Fatalf("channels = %d, want 0", channels)
			}
			if len(diagnostics) != 1 {
				t.Fatalf("diagnostics = %v, want one", diagnostics)
			}
			if diagnostics[0].Code != tt.code {
				t.Fatalf("diagnostic code = %q, want %q", diagnostics[0].Code, tt.code)
			}
			if diagnostics[0].Severity != diag.Error {
				t.Fatalf("diagnostic severity = %v, want Error", diagnostics[0].Severity)
			}
			if diagnostics[0].Context.ByteOffset != magicOffset {
				t.Fatalf("diagnostic offset = %d, want %d", diagnostics[0].Context.ByteOffset, magicOffset)
			}
		})
	}
}

func TestFLT8Unsupported(t *testing.T) {
	channels, diagnostics, err := detectChannels([]byte("FLT8"), Options{})
	if err == nil {
		t.Fatal("detectChannels(FLT8) error = nil, want error")
	}
	if channels != 0 {
		t.Fatalf("channels = %d, want 0", channels)
	}
	if len(diagnostics) != 1 {
		t.Fatalf("diagnostics = %v, want one", diagnostics)
	}
	if diagnostics[0].Code != "E_UNSUPPORTED_LAYOUT" {
		t.Fatalf("diagnostic code = %q, want E_UNSUPPORTED_LAYOUT", diagnostics[0].Code)
	}
	if diagnostics[0].Severity != diag.Error {
		t.Fatalf("diagnostic severity = %v, want Error", diagnostics[0].Severity)
	}
	if diagnostics[0].Context.ByteOffset != magicOffset {
		t.Fatalf("diagnostic offset = %d, want %d", diagnostics[0].Context.ByteOffset, magicOffset)
	}
}

func TestBadMagic(t *testing.T) {
	tests := []struct {
		name  string
		magic []byte
		code  string
	}{
		{name: "unknown printable", magic: []byte("ZZZZ"), code: "E_BAD_MAGIC"},
		{name: "non-printable", magic: []byte{0x00, 0x00, 0x00, 0x00}, code: "E_UNSUPPORTED_LAYOUT"},
		{name: "two digit out of range", magic: []byte("33CH"), code: "E_BAD_CHANNELS"},
		{name: "two digit zero", magic: []byte("00CH"), code: "E_BAD_CHANNELS"},
		{name: "invalid single digit", magic: []byte("0CHN"), code: "E_BAD_MAGIC"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			channels, diagnostics, err := detectChannels(tt.magic, Options{})
			if err == nil {
				t.Fatal("detectChannels() error = nil, want error")
			}
			if channels != 0 {
				t.Fatalf("channels = %d, want 0", channels)
			}
			if len(diagnostics) != 1 {
				t.Fatalf("diagnostics = %v, want one", diagnostics)
			}
			if diagnostics[0].Code != tt.code {
				t.Fatalf("diagnostic code = %q, want %q", diagnostics[0].Code, tt.code)
			}
			if diagnostics[0].Severity != diag.Error {
				t.Fatalf("diagnostic severity = %v, want Error", diagnostics[0].Severity)
			}
			if diagnostics[0].Context.ByteOffset != magicOffset {
				t.Fatalf("diagnostic offset = %d, want %d", diagnostics[0].Context.ByteOffset, magicOffset)
			}
		})
	}
}
