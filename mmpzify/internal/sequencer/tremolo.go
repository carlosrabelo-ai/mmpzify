package sequencer

func tremoloDelta(pos, depth int) int {
	return int(vibTable[pos&0x3F]) * depth / 64
}

func tremoloVolume(base, delta int) int {
	return clampVolume(base + delta)
}

func tremoloTick(state *channelState, speed, depth, tick int) int {
	if speed != 0 || depth != 0 {
		state.tremoloSpeed = speed
		state.tremoloDepth = depth
	}
	if tick == 0 {
		return state.volume
	}
	state.tremoloPos = (state.tremoloPos + state.tremoloSpeed) & 0x3F
	return tremoloVolume(state.volume, tremoloDelta(state.tremoloPos, state.tremoloDepth))
}
