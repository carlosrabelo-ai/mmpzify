package sequencer

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"math"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

const filterCutoff = 3275.0

func filterSample(sample tracker.Sample) tracker.Sample {
	out := sample
	out.PCM = append([]byte(nil), sample.PCM...)
	bytesPerSample := sample.BitDepth / 8
	if bytesPerSample <= 0 {
		bytesPerSample = 1
	}
	channels := sample.Channels
	if channels <= 0 {
		channels = 1
	}
	frameSize := bytesPerSample * channels
	if frameSize <= 0 || len(out.PCM) < frameSize {
		out.Length = len(out.PCM)
		sum := sha256.Sum256(out.PCM)
		out.SHA256 = hex.EncodeToString(sum[:])
		return out
	}
	rate := sample.Rate
	if rate <= 0 {
		rate = 8287
	}
	alpha := 1 - math.Exp(-2*math.Pi*filterCutoff/float64(rate))
	frames := len(out.PCM) / frameSize
	scale := 127.0
	if sample.BitDepth == 16 {
		scale = 32767.0
	}
	for channel := 0; channel < channels; channel++ {
		prev := 0.0
		for frame := 0; frame < frames; frame++ {
			offset := frame*frameSize + channel*bytesPerSample
			var x float64
			if sample.BitDepth == 16 {
				x = float64(int16(binary.LittleEndian.Uint16(out.PCM[offset:offset+2]))) / scale
			} else {
				x = float64(int8(out.PCM[offset])) / scale
			}
			y := prev + alpha*(x-prev)
			prev = y
			if sample.BitDepth == 16 {
				value := int(math.Round(y * scale))
				if value > 32767 {
					value = 32767
				}
				if value < -32768 {
					value = -32768
				}
				binary.LittleEndian.PutUint16(out.PCM[offset:offset+2], uint16(int16(value)))
			} else {
				value := int(math.Round(y * scale))
				if value > 127 {
					value = 127
				}
				if value < -128 {
					value = -128
				}
				out.PCM[offset] = byte(int8(value))
			}
		}
	}
	out.Length = len(out.PCM)
	sum := sha256.Sum256(out.PCM)
	out.SHA256 = hex.EncodeToString(sum[:])
	return out
}
