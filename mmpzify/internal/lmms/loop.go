package lmms

import "github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"

// Schema identifies the LMMS project XML schema.
type Schema int

const (
	Schema12 Schema = iota
)

func trimToLoop(sample tracker.Sample) tracker.Sample {
	if !sample.LoopEnabled {
		return sample
	}
	bytesPerSample := sample.BitDepth / 8
	frameBytes := sample.Channels * bytesPerSample
	if frameBytes <= 0 {
		return sample
	}
	endBytes := (sample.LoopStart + sample.LoopLength) * frameBytes
	if endBytes < len(sample.PCM) {
		sample.PCM = sample.PCM[:endBytes]
	}
	return sample
}

func loopParameters(sample tracker.Sample, schemas ...Schema) (int, float64) {
	if !sample.LoopEnabled {
		return 0, 0
	}
	bytesPerSample := sample.BitDepth / 8
	frameBytes := sample.Channels * bytesPerSample
	if frameBytes <= 0 {
		return 0, 0
	}
	frames := len(sample.PCM) / frameBytes
	if frames == 0 {
		return 0, 0
	}
	if sample.LoopStart == frames {
		return 1, 0.999999
	}
	denominator := frames - 1
	if denominator < 1 {
		denominator = 1
	}
	return 1, float64(sample.LoopStart) / float64(denominator)
}
