package sequencer

import "github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"

func arpeggioDetunes(detune0 float64, x, y, speed int) []tracker.DetunePoint {
	if (x == 0 && y == 0) || speed <= 0 {
		return nil
	}
	offsets := [3]int{0, x, y}
	points := make([]tracker.DetunePoint, speed)
	for tick := 0; tick < speed; tick++ {
		points[tick] = tracker.DetunePoint{
			Tick:  tick,
			Value: detune0 + float64(offsets[tick%3]),
			Prog:  0,
		}
	}
	return points
}
