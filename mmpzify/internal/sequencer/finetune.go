package sequencer

func finetuneOffset(finetune, sampleFinetune int) float64 {
	ft := finetune
	if finetune > 7 {
		ft = finetune - 16
	}
	return float64(ft-sampleFinetune) / 8
}
