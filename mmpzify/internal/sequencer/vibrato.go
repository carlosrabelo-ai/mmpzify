package sequencer

var vibTable = [64]int8{
	0, 12, 25, 37, 49, 60, 71, 81, 90, 98, 106, 112, 117, 122, 125, 126,
	127, 126, 125, 122, 117, 112, 106, 98, 90, 81, 71, 60, 49, 37, 25, 12,
	0, -12, -25, -37, -49, -60, -71, -81, -90, -98, -106, -112, -117, -122, -125, -126,
	-127, -126, -125, -122, -117, -112, -106, -98, -90, -81, -71, -60, -49, -37, -25, -12,
}

func vibratoDelta(pos, depth int) int {
	return waveValue(0, pos, 0) * depth / 16
}

func vibratoDeltaWave(waveform, pos, depth, channel int) int {
	return waveValue(waveform, pos, channel) * depth / 16
}

func vibratoTick(state *channelState, speed, depth, tick int) int {
	if speed != 0 || depth != 0 {
		state.vibratoSpeed = speed
		state.vibratoDepth = depth
	}
	if tick == 0 {
		return state.period
	}
	state.vibratoPos = (state.vibratoPos + state.vibratoSpeed) & 0x3F
	return clampPeriod(state.period + vibratoDeltaWave(state.vibratoWaveform, state.vibratoPos, state.vibratoDepth, state.index))
}
