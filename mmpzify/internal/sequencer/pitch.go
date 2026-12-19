package sequencer

import (
	"math"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func pitchFromPeriod(period int) float64 {
	if period <= 0 {
		return 0
	}
	return float64(tracker.KeyOffset) + 12*math.Log2(float64(tracker.ReferencePeriod)/float64(period))
}

func keyFromPeriod(period int) (int, float64, bool) {
	return applyDetune(pitchFromPeriod(period))
}

func applyDetune(raw float64) (int, float64, bool) {
	key := int(math.Round(raw))
	if key < 0 {
		key = 0
	}
	if key > 127 {
		key = 127
	}
	detune := raw - float64(key)
	if detune > tracker.MaxDetuning {
		return key, tracker.MaxDetuning, true
	}
	if detune < -tracker.MaxDetuning {
		return key, -tracker.MaxDetuning, true
	}
	return key, detune, false
}

func panLMMS(value int) int {
	pan := int(math.Round(float64(value-128) * 100 / 127))
	if pan < -100 {
		return -100
	}
	if pan > 100 {
		return 100
	}
	return pan
}
