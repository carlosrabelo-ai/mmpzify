package sequencer

import "github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"

type pitchTick struct {
	Tick   int
	Period int
}

func effectParam(state *channelState, effect, param int) int {
	var key string
	switch effect {
	case 0x3, 0x5:
		key = "3xx"
	case 0x4, 0x6:
		key = "4xy"
	default:
		return param
	}
	if param != 0 {
		if state.effectMemory == nil {
			state.effectMemory = make(map[string]int)
		}
		state.effectMemory[key] = param
		return param
	}
	return state.effectMemory[key]
}

func detuneForPeriod(period, key int) float64 {
	return pitchFromPeriod(period) - float64(key)
}

func ensureDetuneStart(event *tracker.Event) {
	if len(event.DetunePoints) == 0 || event.DetunePoints[0].Tick != 0 {
		start := tracker.DetunePoint{Tick: 0, Value: event.Detune, Prog: 1}
		event.DetunePoints = append([]tracker.DetunePoint{start}, event.DetunePoints...)
	}
}

func appendDetunePoint(event *tracker.Event, point tracker.DetunePoint) {
	if len(event.DetunePoints) > 0 {
		last := &event.DetunePoints[len(event.DetunePoints)-1]
		if last.Tick == point.Tick {
			last.Value = point.Value
			last.Prog = point.Prog
			return
		}
	}
	event.DetunePoints = append(event.DetunePoints, point)
}

func pitchRelativeTick(pointTick, rowTick, rowTicks, speed, eventTick int) int {
	if speed <= 0 {
		speed = defaultSpeed
	}
	if rowTicks <= 0 {
		rowTicks = ticksPerRow
	}
	absolute := rowTick + pointTick*rowTicks/speed
	return absolute - eventTick
}

func applyPitchPoints(event *tracker.Event, points []pitchTick, rowTick, rowTicks, speed, prog int) {
	if event == nil || len(points) == 0 {
		return
	}
	ensureDetuneStart(event)
	for _, point := range points {
		relative := pitchRelativeTick(point.Tick, rowTick, rowTicks, speed, event.Tick)
		if relative < 0 {
			continue
		}
		appendDetunePoint(event, tracker.DetunePoint{
			Tick:  relative,
			Value: detuneForPeriod(point.Period, event.Key),
			Prog:  prog,
		})
	}
}

func applyDetunePoints(event *tracker.Event, points []tracker.DetunePoint, rowTick, rowTicks, speed int) {
	if event == nil || len(points) == 0 {
		return
	}
	ensureDetuneStart(event)
	for _, point := range points {
		relative := pitchRelativeTick(point.Tick, rowTick, rowTicks, speed, event.Tick)
		if relative < 0 {
			continue
		}
		appendDetunePoint(event, tracker.DetunePoint{
			Tick:  relative,
			Value: point.Value,
			Prog:  point.Prog,
		})
	}
}
