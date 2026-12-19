package textcodec

import "testing"

func TestNULTrimAndControlReplacement(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want string
	}{
		{name: "NUL and trailing spaces", data: []byte("bass   \x00ignored"), want: "bass"},
		{name: "internal spaces kept", data: []byte("a b  "), want: "a b"},
		{name: "empty at NUL", data: []byte{0x00, 'a'}, want: ""},
		{
			name: "control bytes",
			data: []byte{0x01, 0x08, 0x09, 0x0A, 0x0B, 0x0C, 0x0D, 0x0E, 0x1F, 0x1E},
			want: "__\t\n__\r___",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Decode(tt.data); got != tt.want {
				t.Fatalf("Decode(%q) = %q, want %q", tt.data, got, tt.want)
			}
		})
	}
}

func TestCP437Mapping(t *testing.T) {
	tests := []struct {
		name string
		b    byte
		want string
	}{
		{name: "0x7F", b: 0x7F, want: "\u2302"},
		{name: "0x80", b: 0x80, want: "\u00C7"},
		{name: "0x82", b: 0x82, want: "\u00E9"},
		{name: "0x90", b: 0x90, want: "\u00C9"},
		{name: "0xA0", b: 0xA0, want: "\u00E1"},
		{name: "0xB0", b: 0xB0, want: "\u2591"},
		{name: "0xC0", b: 0xC0, want: "\u2514"},
		{name: "0xD0", b: 0xD0, want: "\u2568"},
		{name: "0xE0", b: 0xE0, want: "\u03B1"},
		{name: "0xF0", b: 0xF0, want: "\u2261"},
		{name: "0xFF", b: 0xFF, want: "\u00A0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Decode([]byte{tt.b}); got != tt.want {
				t.Fatalf("Decode(%#x) = %q, want %q", tt.b, got, tt.want)
			}
		})
	}
}
