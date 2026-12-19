package sequencer

func combinedPitch(state *channelState, effect, param, tick int) int {
	switch effect {
	case 0x5:
		effective := effectParam(state, 0x5, param)
		if tick == 0 {
			return state.period
		}
		state.period = toneSlide(state.period, state.targetPeriod, effective)
		return state.period
	case 0x6:
		effective := effectParam(state, 0x6, param)
		return vibratoTick(state, effective>>4, effective&0x0F, tick)
	default:
		return state.period
	}
}
