package sequencer

func clampVolume(volume int) int {
	if volume < 0 {
		return 0
	}
	if volume > 64 {
		return 64
	}
	return volume
}

func volumeSlide(volume, param int) (int, bool) {
	x := param >> 4
	y := param & 0x0F
	switch {
	case x == 0 && y == 0:
		return volume, false
	case x > 0 && y > 0:
		return clampVolume(volume + x - y), false
	case x > 0:
		return clampVolume(volume + x), false
	default:
		return clampVolume(volume - y), false
	}
}

func fineVolume(volume, param int) int {
	switch param >> 4 {
	case 0xA:
		return clampVolume(volume + param&0x0F)
	case 0xB:
		return clampVolume(volume - param&0x0F)
	default:
		return volume
	}
}

func ampValue(channelVolume int) float64 {
	return 100 * float64(channelVolume) / 64
}
