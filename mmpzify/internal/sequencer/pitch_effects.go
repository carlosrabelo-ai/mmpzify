package sequencer

import (
	"math"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

type pitchTick struct {
	Tick   int
	Period int
}

func dispatchPitch(state *channelState, effect, param, speed, cellPeriod, pattern, row, channel int) ([]pitchTick, []diag.Diagnostic) {
	if speed <= 0 {
		speed = defaultSpeed
	}
	if effect == 0xE {
		switch param >> 4 {
		case 0x0:
			state.filterEnabled = param&0x0F == 0
			return nil, nil
		case 0x3:
			state.glissando = param&0x0F != 0
			if !state.glissando {
				state.slidePeriod = 0
			}
			return nil, nil
		case 0x4:
			state.vibratoWaveform = selectWaveform(param & 0x0F)
			return nil, nil
		case 0x7:
			state.tremoloWaveform = selectWaveform(param & 0x0F)
			return nil, nil
		case 0xF:
			state.efxSpeed = param & 0x0F
			return nil, nil
		}
	}
	if !state.noteActive || state.period == 0 {
		return nil, nil
	}
	switch effect {
	case 0x1, 0x2:
		if param == 0 {
			return nil, nil
		}
		period := state.period
		points := make([]pitchTick, 0, speed)
		points = append(points, pitchTick{Tick: 0, Period: period})
		for tick := 1; tick < speed; tick++ {
			if effect == 0x1 {
				period = slideUp(period, param)
			} else {
				period = slideDown(period, param)
			}
			points = append(points, pitchTick{Tick: tick, Period: period})
		}
		state.period = period
		return points, nil
	case 0x3, 0x5:
		effective := effectParam(state, effect, param)
		target := toneTarget(cellPeriod, state)
		if target == 0 || effective == 0 {
			return nil, nil
		}
		if state.glissando {
			slide := state.slidePeriod
			if slide == 0 {
				slide = state.period
			}
			period := state.period
			points := make([]pitchTick, 0, speed)
			points = append(points, pitchTick{Tick: 0, Period: period})
			for tick := 1; tick < speed; tick++ {
				slide = toneSlide(slide, target, effective)
				period = snapGlissandoPeriod(slide)
				points = append(points, pitchTick{Tick: tick, Period: period})
			}
			state.slidePeriod = slide
			state.period = period
			return points, nil
		}
		period := state.period
		points := make([]pitchTick, 0, speed)
		points = append(points, pitchTick{Tick: 0, Period: period})
		for tick := 1; tick < speed; tick++ {
			period = toneSlide(period, target, effective)
			points = append(points, pitchTick{Tick: tick, Period: period})
		}
		state.period = period
		return points, nil
	case 0x4, 0x6:
		effective := effectParam(state, effect, param)
		if effective == 0 {
			return nil, nil
		}
		points := make([]pitchTick, 0, speed)
		points = append(points, pitchTick{Tick: 0, Period: state.period})
		for tick := 1; tick < speed; tick++ {
			points = append(points, pitchTick{Tick: tick, Period: vibratoTick(state, effective>>4, effective&0x0F, tick)})
		}
		return points, nil
	case tracker.EffectS3MFineVibrato:
		x := param >> 4
		y := param & 0x0F
		if x == 0 && y == 0 {
			return nil, nil
		}
		points := make([]pitchTick, 0, speed)
		points = append(points, pitchTick{Tick: 0, Period: state.period})
		for tick := 1; tick < speed; tick++ {
			state.vibratoPos = (state.vibratoPos + x) & 0x3F
			delta := waveValue(state.vibratoWaveform, state.vibratoPos, channel) * y / 64
			points = append(points, pitchTick{Tick: tick, Period: clampPeriod(state.period + delta)})
		}
		return points, nil
	case 0xE:
		sub := param >> 4
		if sub == 1 || sub == 2 {
			period := state.period
			if sub == 1 {
				period = fineSlideUp(period, param&0x0F)
			} else {
				period = fineSlideDown(period, param&0x0F)
			}
			state.period = period
			return []pitchTick{{Tick: 0, Period: period}}, nil
		}
	}
	return nil, nil
}

func effectParam(state *channelState, effect, param int) int {
	var key string
	switch effect {
	case 0x3, 0x5:
		key = "3xx"
	case 0x4, 0x6:
		key = "4xy"
	case 0x7:
		key = "7xy"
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

func snapGlissandoPeriod(period int) int {
	rawPitch := pitchFromPeriod(period)
	snappedKey := int(math.Round(rawPitch))
	snapped := int(math.Round(float64(tracker.ReferencePeriod) * math.Pow(2, float64(tracker.KeyOffset-snappedKey)/12.0)))
	return clampPeriod(snapped)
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
