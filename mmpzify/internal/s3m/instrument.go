package s3m

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/textcodec"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

const (
	instrumentHeaderSize  = 0x50
	instrumentFilenameAt  = 0x01
	instrumentFilenameLen = 12
	instrumentPtrHAt      = 0x0D
	instrumentPtrLAt      = 0x0E
	instrumentLengthAt    = 0x10
	instrumentLoopStartAt = 0x14
	instrumentLoopEndAt   = 0x18
	instrumentVolumeAt    = 0x1C
	instrumentPackAt      = 0x1E
	instrumentFlagsAt     = 0x1F
	instrumentC2SPDAt     = 0x20
	instrumentTitleAt     = 0x30
	instrumentTitleLen    = 28
	defaultSampleRate     = 8363
)

func parseInstruments(data []byte, ptrTableOffset, count, sampleType int, samples []tracker.Sample, strict bool) ([]diag.Diagnostic, error) {
	var diagnostics []diag.Diagnostic
	emptyHash := hashPCM(nil)
	for i := 1; i <= count; i++ {
		if i >= len(samples) {
			break
		}
		entryOffset := ptrTableOffset + 2*(i-1)
		paragraphs := int(binary.LittleEndian.Uint16(data[entryOffset : entryOffset+2]))
		samples[i] = tracker.Sample{Index: i, SHA256: emptyHash}
		if paragraphs == 0 {
			continue
		}
		p := paragraphs * 16
		if p < 0 || p+instrumentHeaderSize > len(data) {
			message := fmt.Sprintf("instrument %d header at %d exceeds file size %d", i, p, len(data))
			diagnostics = append(diagnostics, errorDiagnostic("E_TRUNCATED_S3M", message, p))
			return diagnostics, errors.New(message)
		}
		header := data[p : p+instrumentHeaderSize]
		instrumentType := int(header[0x00])
		switch instrumentType {
		case 0:
			continue
		case 1:
		case 2, 3, 4, 5, 6, 7:
			message := fmt.Sprintf("instrument %d type %d is not supported", i, instrumentType)
			diagnostics = append(diagnostics, diag.Diagnostic{
				Code:     "W_UNSUPPORTED_S3M_INSTRUMENT",
				Severity: diag.Warning,
				Message:  message,
				Context:  diag.Context{ByteOffset: p, Sample: i},
			})
			continue
		default:
			message := fmt.Sprintf("instrument %d has invalid type %d", i, instrumentType)
			diagnostics = append(diagnostics, errorDiagnostic("E_BAD_S3M_HEADER", message, p))
			return diagnostics, errors.New(message)
		}

		pack := int(header[instrumentPackAt])
		if pack != 0 {
			message := fmt.Sprintf("sample %d uses unsupported packing %d", i, pack)
			diagnostics = append(diagnostics, errorDiagnostic("E_UNSUPPORTED_S3M_SAMPLE", message, p+instrumentPackAt))
			return diagnostics, errors.New(message)
		}
		flags := int(header[instrumentFlagsAt])
		bytesPerSample := 1
		if flags&0x04 != 0 {
			bytesPerSample = 2
		}
		channels := 1
		if flags&0x02 != 0 {
			channels = 2
		}

		channelBytes := int(binary.LittleEndian.Uint32(header[instrumentLengthAt:instrumentLengthAt+4]) & 0xFFFF)
		rawLoopStart := int(binary.LittleEndian.Uint32(header[instrumentLoopStartAt : instrumentLoopStartAt+4]))
		rawLoopEnd := int(binary.LittleEndian.Uint32(header[instrumentLoopEndAt : instrumentLoopEndAt+4]))
		volume := int(header[instrumentVolumeAt])
		if volume > 64 {
			message := fmt.Sprintf("sample %d volume %d clamped to 64", i, volume)
			diagnostics = append(diagnostics, diag.Diagnostic{
				Code:     "W_VOLUME_CLAMPED",
				Severity: diag.Warning,
				Message:  message,
				Context:  diag.Context{ByteOffset: p + instrumentVolumeAt, Sample: i},
			})
			volume = 64
		}
		c2spd := int(binary.LittleEndian.Uint32(header[instrumentC2SPDAt : instrumentC2SPDAt+4]))
		if c2spd == 0 {
			c2spd = defaultSampleRate
		}
		ptrH := int(header[instrumentPtrHAt])
		ptrL := int(binary.LittleEndian.Uint16(header[instrumentPtrLAt : instrumentPtrLAt+2]))
		dataOffset := ((ptrH << 16) | ptrL) * 16
		name := textcodec.Decode(header[instrumentTitleAt : instrumentTitleAt+instrumentTitleLen])
		if name == "" {
			name = textcodec.Decode(header[instrumentFilenameAt : instrumentFilenameAt+instrumentFilenameLen])
		}

		frames := channelBytes / bytesPerSample
		oddLength := channelBytes%bytesPerSample != 0
		filePCMBytes := channelBytes * channels
		filePCM := make([]byte, filePCMBytes)
		available := 0
		if dataOffset < len(data) && filePCMBytes > 0 {
			available = len(data) - dataOffset
			if available > filePCMBytes {
				available = filePCMBytes
			}
			copy(filePCM, data[dataOffset:dataOffset+available])
		}
		shortData := available < filePCMBytes
		truncated := shortData || oddLength
		if truncated {
			message := fmt.Sprintf("sample %d truncated: got %d of %d bytes", i, available, filePCMBytes)
			if oddLength && !shortData {
				message = fmt.Sprintf("sample %d channel length %d is not divisible by %d bytes", i, channelBytes, bytesPerSample)
			}
			end := dataOffset + available
			if end > len(data) {
				end = len(data)
			}
			if strict {
				diagnostics = append(diagnostics, diag.Diagnostic{
					Code:     "E_TRUNCATED_SAMPLES",
					Severity: diag.Error,
					Message:  message,
					Context:  diag.Context{ByteOffset: end, Sample: i},
				})
			} else {
				diagnostics = append(diagnostics, diag.Diagnostic{
					Code:     "W_SAMPLE_TRUNCATED",
					Severity: diag.Warning,
					Message:  message,
					Context:  diag.Context{ByteOffset: end, Sample: i},
				})
			}
		}
		pcm := make([]byte, frames*bytesPerSample*channels)
		for frame := 0; frame < frames; frame++ {
			for channel := 0; channel < channels; channel++ {
				source := channel*channelBytes + frame*bytesPerSample
				destination := (frame*channels + channel) * bytesPerSample
				if bytesPerSample == 1 {
					value := filePCM[source]
					if sampleType == 2 {
						value ^= 0x80
					}
					pcm[destination] = value
				} else {
					value := binary.LittleEndian.Uint16(filePCM[source : source+2])
					if sampleType == 2 {
						value ^= 0x8000
					}
					binary.LittleEndian.PutUint16(pcm[destination:destination+2], value)
				}
			}
		}
		sample := tracker.Sample{
			Index:    i,
			Name:     name,
			Length:   len(pcm),
			PCM:      pcm,
			BitDepth: bytesPerSample * 8,
			Channels: channels,
			Rate:     c2spd,
			Volume:   volume,
			Finetune: 0,
			Pan:      0,
			SHA256:   hashPCM(pcm),
		}
		loopStartFrames := rawLoopStart / bytesPerSample
		loopEndFrames := rawLoopEnd / bytesPerSample
		if flags&0x01 != 0 && loopEndFrames > loopStartFrames {
			if loopStartFrames >= frames {
				message := fmt.Sprintf("sample %d loop start %d exceeds length %d", i, loopStartFrames, frames)
				diagnostics = append(diagnostics, diag.Diagnostic{
					Code:     "W_LOOP_CLAMPED",
					Severity: diag.Warning,
					Message:  message,
					Context:  diag.Context{ByteOffset: p + instrumentLoopStartAt, Sample: i},
				})
			} else {
				if loopEndFrames > frames {
					message := fmt.Sprintf("sample %d loop end %d clamped to %d", i, loopEndFrames, frames)
					diagnostics = append(diagnostics, diag.Diagnostic{
						Code:     "W_LOOP_CLAMPED",
						Severity: diag.Warning,
						Message:  message,
						Context:  diag.Context{ByteOffset: p + instrumentLoopEndAt, Sample: i},
					})
					loopEndFrames = frames
				}
				if loopEndFrames > loopStartFrames {
					sample.LoopEnabled = true
					sample.LoopStart = loopStartFrames
					sample.LoopLength = loopEndFrames - loopStartFrames
				}
			}
		}
		samples[i] = sample
		if strict && truncated {
			return diagnostics, fmt.Errorf("truncated sample data")
		}
	}
	return diagnostics, nil
}

func hashPCM(pcm []byte) string {
	sum := sha256.Sum256(pcm)
	return hex.EncodeToString(sum[:])
}
