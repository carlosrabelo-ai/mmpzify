package lmms

import (
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func TestStaticProduct(t *testing.T) {
	cases := []struct {
		sample  float64
		channel float64
		want    int
	}{
		{sample: 64, channel: 64, want: 100},
		{sample: 32, channel: 64, want: 50},
		{sample: 64, channel: 32, want: 50},
		{sample: 32, channel: 32, want: 25},
		{sample: 48, channel: 64, want: 75},
		{sample: 32, channel: 48, want: 38},
	}
	for _, c := range cases {
		if got := staticNoteVolume(c.sample, c.channel); got != c.want {
			t.Fatalf("staticNoteVolume(%v,%v) = %d, want %d", c.sample, c.channel, got, c.want)
		}
	}
	note := tracker.Event{SampleVolume: 32, Volume: 32}
	if got := noteVolume(note); got != 25 {
		t.Fatalf("noteVolume() = %d, want 25", got)
	}
	if got := staticNoteVolume(100, 64); got != 100 {
		t.Fatalf("staticNoteVolume clamp high = %d, want 100", got)
	}
}

func TestSampleZeroVolume(t *testing.T) {
	if got := staticNoteVolume(0, 64); got != 0 {
		t.Fatalf("staticNoteVolume(0,64) = %d, want 0", got)
	}
	if got := staticNoteVolume(64, 0); got != 0 {
		t.Fatalf("staticNoteVolume(64,0) = %d, want 0", got)
	}
}

func TestAutomatedNoteVolume(t *testing.T) {
	cases := []struct {
		sample float64
		want   int
	}{
		{sample: 0, want: 0},
		{sample: 32, want: 50},
		{sample: 64, want: 100},
		{sample: 100, want: 100},
	}
	for _, c := range cases {
		note := tracker.Event{SampleVolume: c.sample, Volume: 0}
		if got := automatedNoteVolume(note); got != c.want {
			t.Fatalf("automatedNoteVolume(%v) = %d, want %d", c.sample, got, c.want)
		}
	}
}
