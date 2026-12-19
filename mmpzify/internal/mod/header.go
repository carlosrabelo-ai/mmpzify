package mod

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

const (
	headerSize        = 0x43C
	sampleHeaderBase  = 0x14
	sampleHeaderSize  = 30
	sampleCount       = 31
	songLengthOffset  = 0x3B6
	restartOffset     = 0x3B7
	orderTableOffset  = 0x3B8
	patternDataOffset = 0x43C
	defaultMaxSize    = 64 << 20
)

// ParseFile reads a MOD file and parses its header.
func ParseFile(path string, opts Options) (*tracker.Project, []diag.Diagnostic, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}

	project, diagnostics, err := ParseBytes(data, path, opts)
	if err != nil {
		return nil, diagnostics, err
	}

	sum := sha256.Sum256(data)
	project.SourceSHA256 = hex.EncodeToString(sum[:])
	return project, diagnostics, nil
}

// ParseBytes parses a MOD header from memory.
func ParseBytes(data []byte, source string, opts Options) (*tracker.Project, []diag.Diagnostic, error) {
	if len(data) == 0 {
		return nil, []diag.Diagnostic{errorDiagnostic("E_EMPTY", "empty input", 0)}, errors.New("empty input")
	}
	if limit := maxFileSize(opts); int64(len(data)) > limit {
		message := fmt.Sprintf("input size %d exceeds limit %d", len(data), limit)
		return nil, []diag.Diagnostic{errorDiagnostic("E_INPUT_TOO_LARGE", message, 0)}, errors.New(message)
	}
	if len(data) < headerSize {
		message := fmt.Sprintf("input size %d is shorter than %d bytes", len(data), headerSize)
		return nil, []diag.Diagnostic{errorDiagnostic("E_TOO_SHORT", message, 0)}, errors.New(message)
	}

	magic := data[magicOffset:patternDataOffset]
	channels, diagnostics, err := detectChannels(magic, opts)
	if err != nil {
		return nil, diagnostics, err
	}

	songLength := int(data[songLengthOffset])
	if songLength < 1 || songLength > 128 {
		message := fmt.Sprintf("song length %d outside 1..128", songLength)
		diagnostics = append(diagnostics, errorDiagnostic("E_BAD_SONG_LENGTH", message, songLengthOffset))
		return nil, diagnostics, errors.New(message)
	}

	project := &tracker.Project{
		Format:     tracker.FormatMOD,
		SourcePath: source,
		Title:      decodeHeaderText(data[0:20]),
		Channels:   channels,
		SongLength: songLength,
		Restart:    int(data[restartOffset]),
		Orders:     make([]int, songLength),
		Samples:    make([]tracker.Sample, sampleCount+1),
		Metadata:   map[string]string{"magic": string(magic)},
	}
	for i := 0; i < songLength; i++ {
		project.Orders[i] = int(data[orderTableOffset+i])
	}

	diagnostics = append(diagnostics, parseSampleHeaders(data, project.Samples)...)
	return project, diagnostics, nil
}

func parseSampleHeaders(data []byte, samples []tracker.Sample) []diag.Diagnostic {
	var diagnostics []diag.Diagnostic
	rate := tracker.ReferenceRate
	for i := 1; i <= sampleCount; i++ {
		offset := sampleHeaderBase + sampleHeaderSize*(i-1)
		header := data[offset : offset+sampleHeaderSize]

		lengthBytes := int(binary.BigEndian.Uint16(header[0x16:])) * 2
		finetune := int(header[0x18] & 0x0F)
		if finetune > 7 {
			finetune -= 16
		}

		volume := int(header[0x19])
		if volume > 64 {
			message := fmt.Sprintf("sample %d volume %d clamped to 64", i, volume)
			diagnostics = append(diagnostics, warningDiagnostic("W_VOLUME_CLAMPED", message, offset+0x19, i))
			volume = 64
		}

		loopStartWords := int(binary.BigEndian.Uint16(header[0x1A:]))
		loopLengthWords := int(binary.BigEndian.Uint16(header[0x1C:]))
		loopStart := loopStartWords * 2
		loopLength := loopLengthWords * 2
		loopEnabled := loopLengthWords > 1 && loopStart < lengthBytes && loopStart+loopLength <= lengthBytes

		if loopLengthWords > 1 && loopStart >= lengthBytes {
			message := fmt.Sprintf("sample %d loop start %d exceeds length %d", i, loopStart, lengthBytes)
			diagnostics = append(diagnostics, warningDiagnostic("W_LOOP_CLAMPED", message, offset+0x1A, i))
			loopLength = 0
			loopEnabled = false
		} else if loopLengthWords > 1 && loopStart+loopLength > lengthBytes {
			message := fmt.Sprintf("sample %d loop length %d clamped to %d", i, loopLength, lengthBytes-loopStart)
			diagnostics = append(diagnostics, warningDiagnostic("W_LOOP_CLAMPED", message, offset+0x1C, i))
			loopLength = lengthBytes - loopStart
			loopEnabled = loopLength > 0
		}

		samples[i] = tracker.Sample{
			Index:       i,
			Name:        decodeHeaderText(header[0:22]),
			Length:      lengthBytes,
			BitDepth:    8,
			Channels:    1,
			Rate:        int(rate),
			LoopStart:   loopStart,
			LoopLength:  loopLength,
			LoopEnabled: loopEnabled,
			Volume:      volume,
			Finetune:    finetune,
		}
	}
	return diagnostics
}

func maxFileSize(opts Options) int64 {
	if opts.MaxFileSize > 0 {
		return opts.MaxFileSize
	}
	return defaultMaxSize
}

func decodeHeaderText(data []byte) string {
	for i, b := range data {
		if b == 0 {
			data = data[:i]
			break
		}
	}
	data = []byte(strings.TrimRight(string(data), " "))
	out := make([]rune, 0, len(data))
	for _, b := range data {
		out = append(out, rune(b))
	}
	return string(out)
}

func errorDiagnostic(code, message string, offset int) diag.Diagnostic {
	return diag.Diagnostic{
		Code:     code,
		Severity: diag.Error,
		Message:  message,
		Context:  diag.Context{ByteOffset: offset},
	}
}

func warningDiagnostic(code, message string, offset, sample int) diag.Diagnostic {
	return diag.Diagnostic{
		Code:     code,
		Severity: diag.Warning,
		Message:  message,
		Context:  diag.Context{ByteOffset: offset, Sample: sample},
	}
}
