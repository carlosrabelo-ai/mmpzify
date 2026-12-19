package sequencer

func e8xPan(nibble int) int {
	return panLMMS(nibble * 255 / 15)
}
