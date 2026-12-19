package mod

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func sampleDataStart(patternCount, channels int) int {
	return patternDataOffset + patternCount*patternRows*channels*cellSize
}

func extractSamples(data []byte, patternCount, channels int, samples []tracker.Sample, strict bool) ([]diag.Diagnostic, error) {
	return extractSamplesAt(data, patternCount, channels, samples, strict, patternDataOffset, sampleCount)
}

func extractSamplesAt(data []byte, patternCount, channels int, samples []tracker.Sample, strict bool, patternOffset, sampleCount int) ([]diag.Diagnostic, error) {
	offset := patternOffset + patternCount*patternRows*channels*cellSize

	var diagnostics []diag.Diagnostic
	truncated := false
	for i := 1; i <= sampleCount; i++ {
		length := samples[i].Length
		pcm := make([]byte, length)

		if length > 0 {
			copied := 0
			if offset < len(data) {
				copied = copy(pcm, data[offset:])
			}
			if copied < length {
				truncated = true
				message := fmt.Sprintf("sample %d truncated: got %d of %d bytes", i, copied, length)
				if strict {
					diagnostics = append(diagnostics, diag.Diagnostic{
						Code:     "E_TRUNCATED_SAMPLES",
						Severity: diag.Error,
						Message:  message,
						Context:  diag.Context{ByteOffset: offset, Sample: i},
					})
				} else {
					diagnostics = append(diagnostics, warningDiagnostic("W_SAMPLE_TRUNCATED", message, offset, i))
				}
			}
		}

		samples[i].PCM = pcm
		sum := sha256.Sum256(pcm)
		samples[i].SHA256 = hex.EncodeToString(sum[:])
		offset += length
	}

	if offset < len(data) {
		diagnostics = append(diagnostics, warningDiagnostic(
			"W_UNUSED_BYTES",
			fmt.Sprintf("%d unused bytes after sample data", len(data)-offset),
			offset,
			0,
		))
	}

	if strict && truncated {
		return diagnostics, fmt.Errorf("truncated sample data")
	}
	return diagnostics, nil
}

func clampLoop(lengthBytes, loopStartWords, loopLengthWords, offset, sampleIndex int) (int, int, bool, []diag.Diagnostic) {
	loopStart := loopStartWords * 2
	loopLength := loopLengthWords * 2
	loopEnabled := loopLengthWords > 1 && loopStart < lengthBytes && loopStart+loopLength <= lengthBytes

	if loopLengthWords > 1 && loopStart >= lengthBytes {
		message := fmt.Sprintf("sample %d loop start %d exceeds length %d", sampleIndex, loopStart, lengthBytes)
		return loopStart, 0, false, []diag.Diagnostic{
			warningDiagnostic("W_LOOP_CLAMPED", message, offset+0x1A, sampleIndex),
		}
	}
	if loopLengthWords > 1 && loopStart+loopLength > lengthBytes {
		message := fmt.Sprintf("sample %d loop length %d clamped to %d", sampleIndex, loopLength, lengthBytes-loopStart)
		return loopStart, lengthBytes - loopStart, lengthBytes-loopStart > 0, []diag.Diagnostic{
			warningDiagnostic("W_LOOP_CLAMPED", message, offset+0x1C, sampleIndex),
		}
	}

	return loopStart, loopLength, loopEnabled, nil
}
