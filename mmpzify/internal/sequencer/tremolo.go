package sequencer

func tremoloDelta(pos, depth int) int {
	return waveValue(0, pos, 0) * depth / 64
}

func tremoloDeltaWave(waveform, pos, depth, channel int) int {
	return waveValue(waveform, pos, channel) * depth / 64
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
	return tremoloVolume(state.volume, tremoloDeltaWave(state.tremoloWaveform, state.tremoloPos, state.tremoloDepth, state.index))
}
