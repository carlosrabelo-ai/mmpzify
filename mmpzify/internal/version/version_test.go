package version

import "testing"

func TestFull(t *testing.T) {
	if String != "0.1.0" {
		t.Fatalf("String = %q, want %q", String, "0.1.0")
	}
	const want = "mmpzify 0.1.0"
	if got := Full(); got != want {
		t.Fatalf("Full() = %q, want %q", got, want)
	}
	if got := Full(); got != want {
		t.Fatalf("repeated Full() = %q, want %q", got, want)
	}
}
