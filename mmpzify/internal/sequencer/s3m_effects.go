package sequencer

func s3mRetriggerVolume(volume, x int) int {
	value := volume
	switch x {
	case 0x1:
		value = volume - 1
	case 0x2:
		value = volume - 2
	case 0x3:
		value = volume - 4
	case 0x4:
		value = volume - 8
	case 0x5:
		value = volume - 16
	case 0x6:
		value = volume * 10 / 16
	case 0x7:
		value = volume / 2
	case 0x9:
		value = volume + 1
	case 0xA:
		value = volume + 2
	case 0xB:
		value = volume + 4
	case 0xC:
		value = volume + 8
	case 0xD:
		value = volume + 16
	case 0xE:
		value = volume * 24 / 16
	case 0xF:
		value = volume * 2
		if value > 64 {
			value = 64
		}
	}
	return clampVolume(value)
}
