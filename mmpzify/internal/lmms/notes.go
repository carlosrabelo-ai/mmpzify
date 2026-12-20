package lmms

import (
	"sort"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func trackNotes(plan *tracker.Plan, track trackSpec) []tracker.Event {
	if plan == nil {
		return nil
	}
	var notes []tracker.Event
	for _, channel := range plan.Channels {
		for _, event := range channel.Events {
			if event.Kind != tracker.EventNoteOn {
				continue
			}
			if event.Channel != track.Channel || event.Sample != track.Sample || event.Offset != track.Offset ||
				event.Filtered != track.Filtered || event.Mutation != track.Mutation {
				continue
			}
			if emptySampleNote(plan, event) {
				continue
			}
			notes = append(notes, event)
		}
	}
	sort.SliceStable(notes, func(i, j int) bool {
		return notes[i].Tick < notes[j].Tick
	})
	return notes
}

func noteDuration(event tracker.Event) int {
	if event.Duration < 1 {
		return 1
	}
	return event.Duration
}

func clampNoteKey(key int) int {
	if key < 0 {
		return 0
	}
	if key > 127 {
		return 127
	}
	return key
}

func clampNotePan(pan int) int {
	if pan < -100 {
		return -100
	}
	if pan > 100 {
		return 100
	}
	return pan
}

func writeNoteElement(writer *Writer, plan *tracker.Plan, event tracker.Event, ampAutomated, panAutomated bool) error {
	if err := writer.OpenTag("note"); err != nil {
		return err
	}
	if err := writer.AttrInt("key", clampNoteKey(event.Key)); err != nil {
		return err
	}
	volume := noteVolume(event)
	if ampAutomated {
		volume = automatedNoteVolume(event)
	}
	if event.Cut && event.CutTick <= event.Tick {
		volume = 0
	}
	if err := writer.AttrInt("vol", volume); err != nil {
		return err
	}
	pan := clampNotePan(event.Pan)
	if panAutomated {
		pan = 0
	}
	if err := writer.AttrInt("pan", pan); err != nil {
		return err
	}
	if err := writer.AttrInt("len", noteDuration(event)); err != nil {
		return err
	}
	if err := writer.AttrInt("pos", event.Tick); err != nil {
		return err
	}
	points, _ := detunePoints(event)
	if len(points) > 0 {
		if err := writer.OpenTag("automationpattern"); err != nil {
			return err
		}
		if err := writer.OpenTag("detuning"); err != nil {
			return err
		}
		if err := writer.AttrInt("pos", 0); err != nil {
			return err
		}
		if err := writer.AttrInt("len", noteDuration(event)); err != nil {
			return err
		}
		if err := writer.Attr("name", "Note detuning"); err != nil {
			return err
		}
		if err := writer.AttrInt("prog", points[0].Prog); err != nil {
			return err
		}
		if err := writer.AttrInt("tens", 0); err != nil {
			return err
		}
		if err := writer.AttrInt("mute", 0); err != nil {
			return err
		}
		for _, point := range points {
			if err := writer.OpenTag("time"); err != nil {
				return err
			}
			if err := writer.AttrInt("pos", point.Tick); err != nil {
				return err
			}
			if err := writer.AttrFloat("value", point.Value, 6); err != nil {
				return err
			}
			if err := writer.CloseTag(); err != nil {
				return err
			}
		}
		if err := writer.CloseTag(); err != nil {
			return err
		}
		if err := writer.CloseTag(); err != nil {
			return err
		}
	}
	return writer.CloseTag()
}
