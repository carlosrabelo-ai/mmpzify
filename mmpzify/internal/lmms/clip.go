package lmms

import "github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"

func clipLength(plan *tracker.Plan) int {
	total := 0
	if plan != nil {
		total = plan.TotalTicks
	}
	if total <= 0 {
		return 192
	}
	return ((total + 191) / 192) * 192
}
