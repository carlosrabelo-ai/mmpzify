package cli

import (
	"bytes"
	"testing"
)

func TestVersion(t *testing.T) {
	const want = "mmpzify 0.1.0\n"

	if got := VersionText(); got != want {
		t.Fatalf("VersionText() = %q, want %q", got, want)
	}
	if got := VersionText(); got != want {
		t.Fatalf("repeated VersionText() = %q, want %q", got, want)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"--version"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run(--version) = %d, want 0", code)
	}
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}
