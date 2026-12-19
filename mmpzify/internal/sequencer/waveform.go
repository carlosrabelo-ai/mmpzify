package sequencer

func waveValue(waveform, pos, channel int) int {
	p := pos & 0x3F
	switch waveform {
	case 0:
		return int(vibTable[p])
	case 1:
		if p < 32 {
			return -4 * p
		}
		return 4 * (p - 32)
	case 2:
		if p < 32 {
			return 127
		}
		return -127
	case 3:
		return int(int8(byte((p*73 + channel*29 + 17) & 0xFF)))
	default:
		return 0
	}
}

func selectWaveform(value int) int {
	if value >= 0 && value <= 3 {
		return value
	}
	return 0
}
