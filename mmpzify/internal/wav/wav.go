// Package wav writes 16-bit PCM WAV files.
package wav

import (
	"encoding/binary"
	"fmt"
	"os"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

// Encode returns a mono/stereo 16-bit PCM WAV for a tracker sample.
func Encode(sample tracker.Sample, rateOverride int) ([]byte, error) {
	if sample.BitDepth != 8 && sample.BitDepth != 16 {
		return nil, fmt.Errorf("wav: unsupported bit depth %d", sample.BitDepth)
	}
	if sample.Channels != 1 && sample.Channels != 2 {
		return nil, fmt.Errorf("wav: unsupported channels %d", sample.Channels)
	}

	rate := sample.Rate
	if rateOverride > 0 {
		rate = rateOverride
	}
	bytesPerSample := sample.BitDepth / 8
	frameBytes := bytesPerSample * sample.Channels
	frames := len(sample.PCM) / frameBytes
	dataSize := frames * sample.Channels * 2

	data := make([]byte, 44+dataSize)
	copy(data[0:4], "RIFF")
	binary.LittleEndian.PutUint32(data[4:8], uint32(36+dataSize))
	copy(data[8:12], "WAVE")
	copy(data[12:16], "fmt ")
	binary.LittleEndian.PutUint32(data[16:20], 16)
	binary.LittleEndian.PutUint16(data[20:22], 1)
	binary.LittleEndian.PutUint16(data[22:24], uint16(sample.Channels))
	binary.LittleEndian.PutUint32(data[24:28], uint32(rate))
	binary.LittleEndian.PutUint32(data[28:32], uint32(rate*sample.Channels*2))
	binary.LittleEndian.PutUint16(data[32:34], uint16(sample.Channels*2))
	binary.LittleEndian.PutUint16(data[34:36], 16)
	copy(data[36:40], "data")
	binary.LittleEndian.PutUint32(data[40:44], uint32(dataSize))

	offset := 44
	for frame := 0; frame < frames; frame++ {
		for channel := 0; channel < sample.Channels; channel++ {
			source := frame*frameBytes + channel*bytesPerSample
			var value int16
			if sample.BitDepth == 8 {
				value = int16(int8(sample.PCM[source])) << 8
			} else {
				value = int16(binary.LittleEndian.Uint16(sample.PCM[source:]))
			}
			binary.LittleEndian.PutUint16(data[offset:], uint16(value))
			offset += 2
		}
	}
	return data, nil
}

// Write writes a 16-bit PCM WAV file.
func Write(path string, sample tracker.Sample, rateOverride int) error {
	data, err := Encode(sample, rateOverride)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
