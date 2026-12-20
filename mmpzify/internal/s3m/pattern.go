package s3m

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func parsePatterns(data []byte, ptrTableOffset, count, instrumentCount int, channelMap [32]int, patterns []tracker.Pattern, channels int, reachable map[int]bool) ([]diag.Diagnostic, error) {
	var diagnostics []diag.Diagnostic
	for patternIndex := 0; patternIndex < count; patternIndex++ {
		entryOffset := ptrTableOffset + 2*patternIndex
		paragraphs := int(binary.LittleEndian.Uint16(data[entryOffset : entryOffset+2]))
		pattern := tracker.Pattern{
			Rows:  patternRows,
			Cells: make([]tracker.Cell, patternRows*channels),
		}
		if paragraphs == 0 {
			patterns[patternIndex] = pattern
			continue
		}
		q := paragraphs * 16
		if q < 0 || q+2 > len(data) {
			message := fmt.Sprintf("pattern %d header at %d exceeds file size %d", patternIndex, q, len(data))
			diagnostics = append(diagnostics, errorDiagnostic("E_TRUNCATED_S3M", message, q))
			return diagnostics, errors.New(message)
		}
		packedLen := int(binary.LittleEndian.Uint16(data[q : q+2]))
		if packedLen < 2 || q+packedLen > len(data) {
			message := fmt.Sprintf("pattern %d packed length %d at %d exceeds file size %d", patternIndex, packedLen, q, len(data))
			diagnostics = append(diagnostics, errorDiagnostic("E_TRUNCATED_S3M", message, q))
			return diagnostics, errors.New(message)
		}
		emitCellDiagnostics := reachable == nil || reachable[patternIndex]
		decoded, patDiagnostics, err := decodePattern(data, q, q+packedLen, patternIndex, instrumentCount, channelMap, channels, emitCellDiagnostics)
		if err != nil {
			diagnostics = append(diagnostics, patDiagnostics...)
			return diagnostics, err
		}
		pattern.Cells = decoded
		patterns[patternIndex] = pattern
		diagnostics = append(diagnostics, patDiagnostics...)
	}
	return diagnostics, nil
}

func s3mReachablePatterns(orders []int, patternCount int) map[int]bool {
	reachable := make(map[int]bool)
	for _, order := range orders {
		if order >= 0 && order < patternCount {
			reachable[order] = true
		}
	}
	return reachable
}

func decodePattern(data []byte, start, end, patternIndex, instrumentCount int, channelMap [32]int, channels int, emitCellDiagnostics bool) ([]tracker.Cell, []diag.Diagnostic, error) {
	cells := make([]tracker.Cell, patternRows*channels)
	var diagnostics []diag.Diagnostic
	pos := start + 2
	row := 0
	for row < patternRows {
		if pos >= end {
			message := fmt.Sprintf("pattern %d ended before row 64 at %d", patternIndex, pos)
			diagnostics = append(diagnostics, errorDiagnostic("E_BAD_S3M_PATTERN", message, pos))
			return nil, diagnostics, errors.New(message)
		}
		what := int(data[pos])
		pos++
		if what == 0 {
			row++
			continue
		}
		channelOriginal := what & 0x1F
		hasNoteInstrument := what&0x20 != 0
		hasVolume := what&0x40 != 0
		hasCommand := what&0x80 != 0

		var note, instrument, volume, command, info byte
		if hasNoteInstrument {
			if pos+2 > end {
				message := fmt.Sprintf("pattern %d truncated note/instrument at %d", patternIndex, pos)
				diagnostics = append(diagnostics, errorDiagnostic("E_BAD_S3M_PATTERN", message, pos))
				return nil, diagnostics, errors.New(message)
			}
			note = data[pos]
			instrument = data[pos+1]
			pos += 2
		}
		noteOffset := pos - 2
		instrumentOffset := pos - 1
		if hasVolume {
			if pos+1 > end {
				message := fmt.Sprintf("pattern %d truncated volume at %d", patternIndex, pos)
				diagnostics = append(diagnostics, errorDiagnostic("E_BAD_S3M_PATTERN", message, pos))
				return nil, diagnostics, errors.New(message)
			}
			volume = data[pos]
			pos++
		}
		volumeOffset := pos - 1
		if hasCommand {
			if pos+2 > end {
				message := fmt.Sprintf("pattern %d truncated command at %d", patternIndex, pos)
				diagnostics = append(diagnostics, errorDiagnostic("E_BAD_S3M_PATTERN", message, pos))
				return nil, diagnostics, errors.New(message)
			}
			command = data[pos]
			info = data[pos+1]
			pos += 2
		}
		commandOffset := pos - 2

		if channelOriginal < 0 || channelOriginal >= len(channelMap) {
			continue
		}
		compact := channelMap[channelOriginal]
		if compact < 0 || compact >= channels {
			continue
		}
		cell := tracker.Cell{}
		context := diag.Context{Pattern: patternIndex, Row: row, Channel: compact}
		emitWarning := func(diagnostic diag.Diagnostic) {
			if emitCellDiagnostics {
				diagnostics = append(diagnostics, diagnostic)
			}
		}

		if hasNoteInstrument {
			if note != 0 {
				octave := int(note >> 4)
				semitone := int(note & 0x0F)
				if octave > 7 || semitone > 11 {
					message := fmt.Sprintf("pattern %d row %d note 0x%02X is invalid", patternIndex, row, note)
					ctx := context
					ctx.ByteOffset = noteOffset
					emitWarning(diag.Diagnostic{
						Code:     "W_BAD_S3M_NOTE",
						Severity: diag.Warning,
						Message:  message,
						Context:  ctx,
					})
				} else {
					noteIndex := octave*12 + semitone
					period := int(math.Round(float64(tracker.ReferencePeriod) * math.Pow(2, float64(48-noteIndex)/12.0)))
					if period < 1 {
						period = 1
					}
					cell.Note = period
				}
			}
			if instrument != 0 {
				if int(instrument) > instrumentCount {
					message := fmt.Sprintf("pattern %d row %d instrument %d exceeds %d", patternIndex, row, instrument, instrumentCount)
					ctx := context
					ctx.ByteOffset = instrumentOffset
					ctx.Sample = int(instrument)
					emitWarning(diag.Diagnostic{
						Code:     "W_S3M_INSTRUMENT_OOB",
						Severity: diag.Warning,
						Message:  message,
						Context:  ctx,
					})
				} else {
					cell.Instrument = int(instrument)
				}
			}
		}
		if hasVolume && volume != 0xFF {
			value := int(volume)
			if value > 64 {
				message := fmt.Sprintf("pattern %d row %d volume %d clamped to 64", patternIndex, row, value)
				ctx := context
				ctx.ByteOffset = volumeOffset
				emitWarning(diag.Diagnostic{
					Code:     "W_VOLUME_CLAMPED",
					Severity: diag.Warning,
					Message:  message,
					Context:  ctx,
				})
				value = 64
			}
			cell.Volume = value
			cell.VolumeSet = true
		}

		if hasCommand {
			effect, param, supported, ignore := mapCommand(int(command), int(info))
			if ignore {
				// A00 is a documented no-op.
			} else if !supported {
				message := fmt.Sprintf("S3M effect %02X is not supported", command)
				if command == 0x13 {
					message = fmt.Sprintf("S3M effect S%02X is not supported", info)
				}
				ctx := context
				ctx.ByteOffset = commandOffset
				ctx.Effect = int(command)
				ctx.Param = int(info)
				emitWarning(diag.Diagnostic{
					Code:     "W_EFFECT_UNSUPPORTED",
					Severity: diag.Warning,
					Message:  message,
					Context:  ctx,
				})
			} else {
				cell.Effect = effect
				cell.Param = param
			}
		}

		cells[row*channels+compact] = cell
	}

	if pos != end {
		message := fmt.Sprintf("pattern %d has %d trailing packed bytes", patternIndex, end-pos)
		diagnostics = append(diagnostics, errorDiagnostic("E_BAD_S3M_PATTERN", message, pos))
		return nil, diagnostics, errors.New(message)
	}
	return cells, diagnostics, nil
}

func mapCommand(command, info int) (effect, param int, supported, ignore bool) {
	switch command {
	case 0x01:
		if info == 0 {
			return 0, 0, true, true
		}
		if info > 31 {
			return 0, 0, false, false
		}
		return 0xF, info, true, false
	case 0x02:
		return 0xB, info, true, false
	case 0x03:
		return 0xD, info, true, false
	case 0x04:
		return 0xA, info, true, false
	case 0x05:
		return 0x2, info, true, false
	case 0x06:
		return 0x1, info, true, false
	case 0x07:
		return 0x3, info, true, false
	case 0x08:
		return 0x4, info, true, false
	case 0x09:
		return tracker.EffectS3MTremor, info, true, false
	case 0x0A:
		return 0x0, info, true, false
	case 0x0B:
		return 0x6, info, true, false
	case 0x0C:
		return 0x5, info, true, false
	case 0x0F:
		return 0x9, info, true, false
	case 0x11:
		return tracker.EffectS3MRetrigger, info, true, false
	case 0x12:
		return tracker.EffectS3MTremolo, info, true, false
	case 0x13:
		x := info & 0x0F
		switch info >> 4 {
		case 0x1:
			if x != 0 {
				return 0xE, 0x31, true, false
			}
			return 0xE, 0x30, true, false
		case 0x3:
			return 0xE, 0x40 | (x & 0x03), true, false
		case 0x4:
			return 0xE, 0x70 | (x & 0x03), true, false
		case 0x8:
			return 0xE, 0x80 | x, true, false
		case 0xC:
			if x == 0 {
				return 0, 0, true, true
			}
			return 0xE, 0xC0 | x, true, false
		case 0xD:
			if x == 0 {
				return 0, 0, true, true
			}
			return 0xE, 0xD0 | x, true, false
		default:
			return 0, 0, false, false
		}
	case 0x14:
		return 0xF, info, true, false
	case 0x15:
		return tracker.EffectS3MFineVibrato, info, true, false
	case 0x18:
		pan := info * 2
		if pan > 255 {
			pan = 255
		}
		return 0x8, pan, true, false
	default:
		return 0, 0, false, false
	}
}
