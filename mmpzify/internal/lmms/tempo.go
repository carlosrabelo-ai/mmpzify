package lmms

import (
	"sort"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

const tempoObjectID = 2001

func tempoValue(point tracker.TempoPoint) float64 {
	if point.BPMLmms != 0 {
		return point.BPMLmms
	}
	if point.BPM != 0 {
		return float64(point.BPM)
	}
	return 0
}

func sortedTempoPoints(plan *tracker.Plan) []tracker.TempoPoint {
	if plan == nil || len(plan.Tempo) == 0 {
		return nil
	}
	points := append([]tracker.TempoPoint(nil), plan.Tempo...)
	sort.SliceStable(points, func(i, j int) bool {
		return points[i].Tick < points[j].Tick
	})
	return points
}

func tempoAutomationLength(plan *tracker.Plan, points []tracker.TempoPoint) int {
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

func writeTempoTrack(writer *Writer, plan *tracker.Plan, points []tracker.TempoPoint) error {
	if err := writer.OpenTag("track"); err != nil {
		return err
	}
	if err := writer.Attr("type", "5"); err != nil {
		return err
	}
	if err := writer.Attr("name", "AUTO Tempo"); err != nil {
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
	if err := writer.AttrInt("len", tempoAutomationLength(plan, points)); err != nil {
		return err
	}
	if err := writer.Attr("name", "bpm"); err != nil {
		return err
	}
	if err := writer.AttrInt("prog", 0); err != nil {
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
		if err := writer.AttrFloat("value", tempoValue(point), 3); err != nil {
			return err
		}
		if err := writer.CloseTag(); err != nil {
			return err
		}
	}
	if err := writer.OpenTag("object"); err != nil {
		return err
	}
	if err := writer.AttrInt("id", tempoObjectID); err != nil {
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
