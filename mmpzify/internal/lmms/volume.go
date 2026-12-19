package lmms

import (
	"math"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func staticNoteVolume(sampleVolume, channelVolume float64) int {
	value := int(math.Round(100 * (sampleVolume / 64) * (channelVolume / 64)))
	if value < 0 {
		return 0
	}
	if value > 100 {
		return 100
	}
	return value
}

func noteVolume(note tracker.Event) int {
	return staticNoteVolume(note.SampleVolume, note.Volume)
}

func automatedNoteVolume(note tracker.Event) int {
	value := int(math.Round(100 * (note.SampleVolume / 64)))
	if value < 0 {
		return 0
	}
	if value > 100 {
		return 100
	}
	return value
}

func clampChannelVolume(param int) (int, bool) {
	if param > 64 {
		return 64, true
	}
	if param < 0 {
		return 0, true
	}
	return param, false
}
