// Package s3m parses ScreamTracker III (S3M) modules.
package s3m

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/textcodec"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

const (
	headerSize        = 0x60
	signatureOffset   = 0x2C
	orderTableOffset  = 0x60
	maxOrders         = 1024
	maxInstruments    = 255
	maxPatterns       = 1024
	defaultMaxSize    = 64 << 20
	channelSettingsAt = 0x40
	patternRows       = 64
)

// Options controls S3M parsing.
type Options struct {
	Strict      bool
	MaxFileSize int64
}

// Detect reports whether data carries the S3M header signature.
func Detect(data []byte) bool {
	return len(data) >= 0x30 && string(data[signatureOffset:signatureOffset+4]) == "SCRM"
}

// ParseFile reads and parses an S3M file, setting its source SHA-256.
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

// ParseBytes parses an S3M header and order table from memory.
func ParseBytes(data []byte, source string, opts Options) (*tracker.Project, []diag.Diagnostic, error) {
	if len(data) == 0 {
		return nil, []diag.Diagnostic{errorDiagnostic("E_EMPTY", "empty input", 0)}, errors.New("empty input")
	}
	limit := opts.MaxFileSize
	if limit <= 0 {
		limit = defaultMaxSize
	}
	if int64(len(data)) > limit {
		message := fmt.Sprintf("input size %d exceeds limit %d", len(data), limit)
		return nil, []diag.Diagnostic{errorDiagnostic("E_INPUT_TOO_LARGE", message, 0)}, errors.New(message)
	}
	if len(data) < 0x30 {
		message := fmt.Sprintf("input size %d is shorter than %d bytes", len(data), 0x30)
		return nil, []diag.Diagnostic{errorDiagnostic("E_TRUNCATED_S3M", message, len(data))}, errors.New(message)
	}
	if len(data) < headerSize {
		message := fmt.Sprintf("input size %d is shorter than S3M header %d bytes", len(data), headerSize)
		return nil, []diag.Diagnostic{errorDiagnostic("E_TRUNCATED_S3M", message, len(data))}, errors.New(message)
	}
	if data[0x1C] != 0x1A {
		message := fmt.Sprintf("invalid S3M signature byte 0x%02X at 0x1C", data[0x1C])
		return nil, []diag.Diagnostic{errorDiagnostic("E_BAD_S3M_HEADER", message, 0x1C)}, errors.New(message)
	}
	if data[0x1D] != 0x10 {
		message := fmt.Sprintf("invalid S3M type byte 0x%02X at 0x1D", data[0x1D])
		return nil, []diag.Diagnostic{errorDiagnostic("E_BAD_S3M_HEADER", message, 0x1D)}, errors.New(message)
	}
	if string(data[signatureOffset:signatureOffset+4]) != "SCRM" {
		return nil, []diag.Diagnostic{errorDiagnostic("E_BAD_S3M_HEADER", "missing SCRM signature", signatureOffset)}, errors.New("missing SCRM signature")
	}

	orderCount := int(binary.LittleEndian.Uint16(data[0x20:0x22]))
	instrumentCount := int(binary.LittleEndian.Uint16(data[0x22:0x24]))
	patternCount := int(binary.LittleEndian.Uint16(data[0x24:0x26]))
	sampleType := int(binary.LittleEndian.Uint16(data[0x2A:0x2C]))
	trackerVersion := binary.LittleEndian.Uint16(data[0x28:0x2A])
	if orderCount < 1 || orderCount > maxOrders {
		message := fmt.Sprintf("order count %d outside 1..%d", orderCount, maxOrders)
		return nil, []diag.Diagnostic{errorDiagnostic("E_BAD_S3M_HEADER", message, 0x20)}, errors.New(message)
	}
	if instrumentCount > maxInstruments {
		message := fmt.Sprintf("instrument count %d outside 0..%d", instrumentCount, maxInstruments)
		return nil, []diag.Diagnostic{errorDiagnostic("E_BAD_S3M_HEADER", message, 0x22)}, errors.New(message)
	}
	if patternCount < 1 || patternCount > maxPatterns {
		message := fmt.Sprintf("pattern count %d outside 1..%d", patternCount, maxPatterns)
		return nil, []diag.Diagnostic{errorDiagnostic("E_BAD_S3M_HEADER", message, 0x24)}, errors.New(message)
	}
	if sampleType != 1 && sampleType != 2 {
		message := fmt.Sprintf("unsupported S3M sample type %d", sampleType)
		return nil, []diag.Diagnostic{errorDiagnostic("E_BAD_S3M_HEADER", message, 0x2A)}, errors.New(message)
	}

	instrumentPtrOffset := orderTableOffset + orderCount
	patternPtrOffset := instrumentPtrOffset + 2*instrumentCount
	tableEnd := patternPtrOffset + 2*patternCount
	if tableEnd > len(data) {
		message := fmt.Sprintf("S3M tables end at %d beyond file size %d", tableEnd, len(data))
		return nil, []diag.Diagnostic{errorDiagnostic("E_TRUNCATED_S3M", message, len(data))}, errors.New(message)
	}

	channelMap, channelPan, channels, channelDiagnostics, err := selectChannels(data[channelSettingsAt : channelSettingsAt+32])
	if err != nil {
		return nil, channelDiagnostics, err
	}

	rawOrders := data[orderTableOffset : orderTableOffset+orderCount]
	songLength := orderCount
	for i, value := range rawOrders {
		if value == 0xFF {
			songLength = i
			break
		}
	}
	if songLength == 0 {
		return nil, []diag.Diagnostic{errorDiagnostic("E_BAD_S3M_HEADER", "order list has no playable orders", orderTableOffset)}, errors.New("order list has no playable orders")
	}
	orders := make([]int, songLength)
	for i := 0; i < songLength; i++ {
		orders[i] = int(rawOrders[i])
	}

	initialSpeed := int(data[0x31])
	speed := initialSpeed
	if speed == 0 {
		speed = 6
	}
	initialTempo := int(data[0x32])
	tempo := initialTempo
	if tempo == 0 {
		tempo = 125
	}
	metadata := map[string]string{
		"magic":           "SCRM",
		"tracker_version": fmt.Sprintf("%04X", trackerVersion),
		"initial_speed":   strconv.Itoa(initialSpeed),
		"initial_tempo":   strconv.Itoa(initialTempo),
		"global_volume":   strconv.Itoa(int(data[0x30])),
		"sample_type":     strconv.Itoa(sampleType),
		"speed":           strconv.Itoa(speed),
		"tempo":           strconv.Itoa(tempo),
	}

	project := &tracker.Project{
		Format:     tracker.FormatS3M,
		SourcePath: source,
		Title:      textcodec.Decode(data[0:28]),
		Channels:   channels,
		ChannelPan: channelPan,
		SongLength: songLength,
		Restart:    0,
		Orders:     orders,
		Patterns:   make([]tracker.Pattern, patternCount),
		Samples:    make([]tracker.Sample, instrumentCount+1),
		Metadata:   metadata,
	}

	instrumentDiagnostics, instrumentErr := parseInstruments(
		data, instrumentPtrOffset, instrumentCount, sampleType, project.Samples, opts.Strict,
	)
	diagnostics := append(channelDiagnostics, instrumentDiagnostics...)
	if instrumentErr != nil {
		if opts.Strict {
			_, _ = promoteWarnings(nil, diagnostics)
		}
		return nil, diagnostics, instrumentErr
	}
	patternDiagnostics, patternErr := parsePatterns(
		data, patternPtrOffset, patternCount, instrumentCount, channelMap, project.Patterns, channels,
		s3mReachablePatterns(project.Orders, patternCount),
	)
	diagnostics = append(diagnostics, patternDiagnostics...)
	if patternErr != nil {
		if opts.Strict {
			_, _ = promoteWarnings(nil, diagnostics)
		}
		return nil, diagnostics, patternErr
	}
	if opts.Strict {
		promoted, promotionErr := promoteWarnings(project, diagnostics)
		return promoted, diagnostics, promotionErr
	}
	return project, diagnostics, nil
}

func selectChannels(settings []byte) ([32]int, []int, int, []diag.Diagnostic, error) {
	var channelMap [32]int
	for i := range channelMap {
		channelMap[i] = -1
	}
	var channelPan []int
	active := 0
	var diagnostics []diag.Diagnostic
	for i, setting := range settings {
		switch {
		case setting <= 15:
			channelMap[i] = active
			if setting <= 7 {
				channelPan = append(channelPan, -100)
			} else {
				channelPan = append(channelPan, 100)
			}
			active++
		case setting <= 127:
			message := fmt.Sprintf("unsupported S3M channel setting %d at channel %d", setting, i)
			diagnostics = append(diagnostics, diag.Diagnostic{
				Code:     "W_UNSUPPORTED_S3M_CHANNEL",
				Severity: diag.Warning,
				Message:  message,
				Context:  diag.Context{ByteOffset: channelSettingsAt + i, Channel: i},
			})
		}
	}
	if active == 0 {
		message := "S3M header has no active PCM channels"
		diagnostics = append(diagnostics, errorDiagnostic("E_BAD_S3M_HEADER", message, channelSettingsAt))
		return channelMap, nil, 0, diagnostics, errors.New(message)
	}
	return channelMap, channelPan, active, diagnostics, nil
}

func promoteWarnings(project *tracker.Project, diagnostics []diag.Diagnostic) (*tracker.Project, error) {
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
		return project, nil
	}
	return nil, fmt.Errorf("%s: %s", first.Code, first.Message)
}

func errorDiagnostic(code, message string, offset int) diag.Diagnostic {
	return diag.Diagnostic{
		Code:     code,
		Severity: diag.Error,
		Message:  message,
		Context:  diag.Context{ByteOffset: offset},
	}
}
