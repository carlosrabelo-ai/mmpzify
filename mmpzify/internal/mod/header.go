package mod

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"os"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/textcodec"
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

	layout, channels, diagnostics, err := detectLayout(data, opts)
	if err != nil {
		return nil, diagnostics, err
	}

	songLength := int(data[layout.songLengthOffset])
	if songLength < 1 || songLength > 128 {
		message := fmt.Sprintf("song length %d outside 1..128", songLength)
		diagnostics = append(diagnostics, errorDiagnostic("E_BAD_SONG_LENGTH", message, layout.songLengthOffset))
		return nil, diagnostics, errors.New(message)
	}

	rawOrders := data[layout.orderTableOffset : layout.orderTableOffset+128]
	patternCount, patternDiagnostics, err := computePatternCountAtOffsets(
		rawOrders, songLength, channels, len(data), layout.patternDataOffset, layout.orderTableOffset,
	)
	if err != nil {
		diagnostics = append(diagnostics, patternDiagnostics...)
		return nil, diagnostics, err
	}
	diagnostics = append(diagnostics, patternDiagnostics...)

	metadata := map[string]string{}
	if layout.fifteen {
		metadata["layout"] = "15-sample"
		metadata["magic"] = ""
	} else {
		metadata["magic"] = string(data[magicOffset:patternDataOffset])
	}
	project := &tracker.Project{
		Format:     tracker.FormatMOD,
		SourcePath: source,
		Title:      textcodec.Decode(data[0:20]),
		Channels:   channels,
		SongLength: songLength,
		Restart:    int(data[layout.restartOffset]),
		Orders:     make([]int, songLength),
		Samples:    make([]tracker.Sample, layout.samplesLen),
		Metadata:   metadata,
	}
	for i := 0; i < songLength; i++ {
		project.Orders[i] = int(data[layout.orderTableOffset+i])
	}

	project.Patterns, patternDiagnostics = parsePatternsAtReachable(
		data, patternCount, channels, layout.patternDataOffset, layout.maxSample,
		reachablePatterns(project.Orders, patternCount),
	)
	diagnostics = append(diagnostics, patternDiagnostics...)
	diagnostics = append(diagnostics, parseSampleHeadersAt(
		data, project.Samples, layout.sampleHeaderBase, layout.sampleCount,
	)...)

	sampleDiagnostics, err := extractSamplesAt(
		data, patternCount, channels, project.Samples, opts.Strict,
		layout.patternDataOffset, layout.sampleCount,
	)
	diagnostics = append(diagnostics, sampleDiagnostics...)
	if err != nil {
		if opts.Strict {
			_, diagnostics, _ = promoteWarnings(project, diagnostics)
		}
		return nil, diagnostics, err
	}
	if opts.Strict {
		return promoteWarnings(project, diagnostics)
	}
	return project, diagnostics, nil
}

func promoteWarnings(project *tracker.Project, diagnostics []diag.Diagnostic) (*tracker.Project, []diag.Diagnostic, error) {
	var first *diag.Diagnostic
	for i := range diagnostics {
		if diagnostics[i].Severity != diag.Warning {
			continue
		}
		diagnostics[i].Severity = diag.Error
		if first == nil {
			first = &diagnostics[i]
		}
	}
	if first == nil {
		return project, diagnostics, nil
	}
	return nil, diagnostics, fmt.Errorf("%s: %s", first.Code, first.Message)
}

func parseSampleHeaders(data []byte, samples []tracker.Sample) []diag.Diagnostic {
	return parseSampleHeadersAt(data, samples, sampleHeaderBase, sampleCount)
}

func parseSampleHeadersAt(data []byte, samples []tracker.Sample, base, count int) []diag.Diagnostic {
	var diagnostics []diag.Diagnostic
	rate := tracker.ReferenceRate
	for i := 1; i <= count; i++ {
		offset := base + sampleHeaderSize*(i-1)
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
		loopStart, loopLength, loopEnabled, loopDiagnostics := clampLoop(lengthBytes, loopStartWords, loopLengthWords, offset, i)
		diagnostics = append(diagnostics, loopDiagnostics...)

		samples[i] = tracker.Sample{
			Index:       i,
			Name:        textcodec.Decode(header[0:22]),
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
