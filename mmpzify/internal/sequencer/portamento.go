package sequencer

const (
	minPeriod = 113
	maxPeriod = 856
)

func clampPeriod(period int) int {
	if period < minPeriod {
		return minPeriod
	}
	if period > maxPeriod {
		return maxPeriod
	}
	return period
}

func slideUp(period, param int) int {
	if param == 0 {
		return period
	}
	return clampPeriod(period - param)
}

func slideDown(period, param int) int {
	if param == 0 {
		return period
	}
	return clampPeriod(period + param)
}

func toneSlide(period, target, param int) int {
	if param == 0 {
		return period
	}
	if period > target {
		period -= param
		if period < target {
			period = target
		}
	} else if period < target {
		period += param
		if period > target {
			period = target
		}
	}
	return clampPeriod(period)
}

func fineSlideUp(period, param int) int {
	return clampPeriod(period - param)
}

func fineSlideDown(period, param int) int {
	return clampPeriod(period + param)
}

func toneTarget(cellPeriod int, state *channelState) int {
	if cellPeriod != 0 {
		state.targetPeriod = cellPeriod
	}
	return state.targetPeriod
}
