package lmms

import (
	"errors"
	"fmt"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

const (
	firstAutomationID = 1000
	lastAutomationID  = 1999
)

// ErrAutomationIDExhausted indicates the per-track automation ID range was exhausted.
var ErrAutomationIDExhausted = errors.New("E_AUTOMATION_ID_EXHAUSTED")

type automationSpec struct {
	Amp   []tracker.AutomationPoint
	Pan   []tracker.AutomationPoint
	AmpID int
	PanID int
}

type automationMapKey struct {
	Channel  int
	Sample   int
	Offset   int
	Filtered bool
	Mutation int
}

func automationKey(channel, sample, offset int, filtered bool, mutation int) automationMapKey {
	return automationMapKey{Channel: channel, Sample: sample, Offset: offset, Filtered: filtered, Mutation: mutation}
}

func buildAutomationLayout(plan *tracker.Plan, tracks []trackSpec) map[automationMapKey]automationSpec {
	layout, _ := buildAutomationLayoutChecked(plan, tracks)
	return layout
}

func buildAutomationLayoutChecked(plan *tracker.Plan, tracks []trackSpec) (map[automationMapKey]automationSpec, error) {
	layout := make(map[automationMapKey]automationSpec, len(tracks))
	if plan == nil {
		return layout, nil
	}
	curves := make(map[automationMapKey]automationSpec)
	for _, automation := range plan.Automation {
		key := automationKey(automation.Channel, automation.Sample, automation.Offset, automation.Filtered, automation.Mutation)
		spec := curves[key]
		spec.Amp = append(spec.Amp, automation.Amp...)
		spec.Pan = append(spec.Pan, automation.Pan...)
		curves[key] = spec
	}

	next := firstAutomationID
	for _, track := range tracks {
		key := automationKey(track.Channel, track.Sample, track.Offset, track.Filtered, track.Mutation)
		spec := curves[key]
		if len(spec.Amp) > 0 {
			if next > lastAutomationID {
				return nil, fmt.Errorf("%w: required more than %d automation IDs", ErrAutomationIDExhausted, lastAutomationID-firstAutomationID+1)
			}
			spec.AmpID = next
			next++
		}
		if len(spec.Pan) > 0 {
			if next > lastAutomationID {
				return nil, fmt.Errorf("%w: required more than %d automation IDs", ErrAutomationIDExhausted, lastAutomationID-firstAutomationID+1)
			}
			spec.PanID = next
			next++
		}
		if spec.AmpID != 0 || spec.PanID != 0 {
			layout[key] = spec
		}
	}
	return layout, nil
}

func automationLength(plan *tracker.Plan, points []tracker.AutomationPoint) int {
	length := 0
	if plan != nil {
		length = plan.TotalTicks
	}
	for _, point := range points {
		if point.Tick > length {
			length = point.Tick
		}
	}
	return length
}

func writeAmpModel(writer *Writer, spec automationSpec) error {
	if spec.AmpID == 0 || len(spec.Amp) == 0 {
		return nil
	}
	if err := writer.OpenTag("amp"); err != nil {
		return err
	}
	if err := writer.AttrInt("id", spec.AmpID); err != nil {
		return err
	}
	if err := writer.AttrFloat("value", spec.Amp[0].Value, 6); err != nil {
		return err
	}
	if err := writer.Attr("scale_type", "linear"); err != nil {
		return err
	}
	return writer.CloseTag()
}

func writePanModel(writer *Writer, spec automationSpec) error {
	if spec.PanID == 0 || len(spec.Pan) == 0 {
		return nil
	}
	if err := writer.OpenTag("pan"); err != nil {
		return err
	}
	if err := writer.AttrInt("id", spec.PanID); err != nil {
		return err
	}
	if err := writer.AttrFloat("value", spec.Pan[0].Value, 6); err != nil {
		return err
	}
	if err := writer.Attr("scale_type", "linear"); err != nil {
		return err
	}
	return writer.CloseTag()
}

func writeAutomationTrack(writer *Writer, plan *tracker.Plan, track trackSpec, points []tracker.AutomationPoint, id int, name string) error {
	if id == 0 || len(points) == 0 {
		return nil
	}
	if err := writer.OpenTag("track"); err != nil {
		return err
	}
	if err := writer.Attr("type", "5"); err != nil {
		return err
	}
	if err := writer.Attr("name", "AUTO "+track.Name+" · "+name); err != nil {
		return err
	}
	if err := writer.Attr("solo", "0"); err != nil {
		return err
	}
	if err := writer.Attr("muted", "0"); err != nil {
		return err
	}
	if err := writer.OpenTag("automationtrack"); err != nil {
		return err
	}
	if err := writer.CloseTag(); err != nil {
		return err
	}
	if err := writer.OpenTag("automationpattern"); err != nil {
		return err
	}
	if err := writer.AttrInt("pos", 0); err != nil {
		return err
	}
	if err := writer.AttrInt("len", automationLength(plan, points)); err != nil {
		return err
	}
	if err := writer.Attr("name", name); err != nil {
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
	if err := writer.OpenTag("object"); err != nil {
		return err
	}
	if err := writer.AttrInt("id", id); err != nil {
		return err
	}
	if err := writer.CloseTag(); err != nil {
		return err
	}
	if err := writer.CloseTag(); err != nil {
		return err
	}
	return writer.CloseTag()
}
