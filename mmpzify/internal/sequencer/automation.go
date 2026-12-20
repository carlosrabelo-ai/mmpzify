package sequencer

import (
	"sort"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

type automationMapKey struct {
	Channel  int
	Sample   int
	Offset   int
	Filtered bool
	Mutation int
}

type automationBuilder struct {
	curves map[automationMapKey]*tracker.TrackAutomation
}

func newAutomationBuilder() *automationBuilder {
	return &automationBuilder{curves: make(map[automationMapKey]*tracker.TrackAutomation)}
}

func (b *automationBuilder) amp(event *tracker.Event, tick, channelVolume, prog int) {
	key := automationMapKey{
		Channel: event.Channel, Sample: event.Sample, Offset: event.Offset,
		Filtered: event.Filtered, Mutation: event.Mutation,
	}
	curve := b.curves[key]
	if curve == nil {
		curve = &tracker.TrackAutomation{
			Channel: event.Channel, Sample: event.Sample, Offset: event.Offset,
			Filtered: event.Filtered, Mutation: event.Mutation,
		}
		b.curves[key] = curve
	}
	point := tracker.AutomationPoint{Tick: tick, Value: ampValue(channelVolume), Prog: prog}
	if len(curve.Amp) > 0 && curve.Amp[len(curve.Amp)-1].Tick == tick {
		curve.Amp[len(curve.Amp)-1] = point
		return
	}
	curve.Amp = append(curve.Amp, point)
}

func (b *automationBuilder) hasAmp(event *tracker.Event) bool {
	curve := b.curves[automationMapKey{
		Channel: event.Channel, Sample: event.Sample, Offset: event.Offset,
		Filtered: event.Filtered, Mutation: event.Mutation,
	}]
	return curve != nil && len(curve.Amp) > 0
}

func (b *automationBuilder) pan(event *tracker.Event, tick, value, prog int) {
	key := automationMapKey{
		Channel: event.Channel, Sample: event.Sample, Offset: event.Offset,
		Filtered: event.Filtered, Mutation: event.Mutation,
	}
	curve := b.curves[key]
	if curve == nil {
		curve = &tracker.TrackAutomation{
			Channel: event.Channel, Sample: event.Sample, Offset: event.Offset,
			Filtered: event.Filtered, Mutation: event.Mutation,
		}
		b.curves[key] = curve
	}
	point := tracker.AutomationPoint{Tick: tick, Value: float64(value), Prog: prog}
	if len(curve.Pan) > 0 && curve.Pan[len(curve.Pan)-1].Tick == tick {
		curve.Pan[len(curve.Pan)-1] = point
		return
	}
	curve.Pan = append(curve.Pan, point)
}

func (b *automationBuilder) build() []tracker.TrackAutomation {
	out := make([]tracker.TrackAutomation, 0, len(b.curves))
	for _, curve := range b.curves {
		out = append(out, *curve)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Channel != out[j].Channel {
			return out[i].Channel < out[j].Channel
		}
		if out[i].Sample != out[j].Sample {
			return out[i].Sample < out[j].Sample
		}
		if out[i].Offset != out[j].Offset {
			return out[i].Offset < out[j].Offset
		}
		if out[i].Filtered != out[j].Filtered {
			return !out[i].Filtered
		}
		return out[i].Mutation < out[j].Mutation
	})
	return out
}
