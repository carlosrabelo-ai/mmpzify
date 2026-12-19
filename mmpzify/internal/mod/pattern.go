package mod

import (
	"fmt"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

const (
	patternRows  = 64
	cellSize     = 4
	maxPatterns  = 128
	maxSampleNum = 31
)

func computePatternCount(orders []byte, songLength, channels, dataLen int) (int, []diag.Diagnostic, error) {
	return computePatternCountAt(orders, songLength, channels, dataLen, patternDataOffset)
}

func computePatternCountAt(orders []byte, songLength, channels, dataLen, patternDataOffset int) (int, []diag.Diagnostic, error) {
	return computePatternCountAtOffsets(orders, songLength, channels, dataLen, patternDataOffset, orderTableOffset)
}

func computePatternCountAtOffsets(orders []byte, songLength, channels, dataLen, patternDataOffset, tableOffset int) (int, []diag.Diagnostic, error) {
	all := patternCount(orders)
	if all == 0 || all > maxPatterns {
		return badOrderAt(fmt.Sprintf("pattern count %d outside 1..%d", all, maxPatterns), tableOffset)
	}

	playedOrders := orders
	if songLength < len(playedOrders) {
		playedOrders = playedOrders[:songLength]
	}
	played := patternCount(playedOrders)

	patternSize := patternRows * channels * cellSize
	available := dataLen - patternDataOffset
	if available < 0 {
		available = 0
	}
	if all*patternSize <= available {
		return all, nil, nil
	}

	fallback := diag.Diagnostic{
		Code:     "W_PATTERN_COUNT_FALLBACK",
		Severity: diag.Warning,
		Message:  fmt.Sprintf("pattern count %d does not fit; falling back to %d", all, played),
		Context:  diag.Context{ByteOffset: patternDataOffset},
	}
	if played == 0 || played > maxPatterns {
		message := fmt.Sprintf("played pattern count %d outside 1..%d", played, maxPatterns)
		return 0, []diag.Diagnostic{fallback, errorDiag("E_BAD_ORDER", message, tableOffset)}, fmt.Errorf("%s", message)
	}
	if played*patternSize <= available {
		return played, []diag.Diagnostic{fallback}, nil
	}

	message := fmt.Sprintf("pattern data needs %d bytes; file provides %d", played*patternSize, available)
	return 0, []diag.Diagnostic{
		fallback,
		errorDiag("E_TRUNCATED_PATTERNS", message, patternDataOffset),
	}, fmt.Errorf("%s", message)
}

func patternCount(orders []byte) int {
	maxOrder := -1
	for _, order := range orders {
		if order >= 128 {
			continue
		}
		if int(order) > maxOrder {
			maxOrder = int(order)
		}
	}
	if maxOrder < 0 {
		return 0
	}
	return maxOrder + 1
}

func decodeCell(cell []byte, offset int) (tracker.Cell, []diag.Diagnostic) {
	return decodeCellWithMax(cell, offset, maxSampleNum)
}

func decodeCellWithMax(cell []byte, offset, maxSample int) (tracker.Cell, []diag.Diagnostic) {
	if len(cell) < cellSize {
		return tracker.Cell{}, nil
	}

	b0, b1, b2, b3 := cell[0], cell[1], cell[2], cell[3]
	sampleNumber := int(b0&0xF0) | int(b2>>4)
	period := int(b0&0x0F)<<8 | int(b1)
	effect := int(b2 & 0x0F)
	param := int(b3)

	var diagnostics []diag.Diagnostic
	if sampleNumber > maxSample {
		diagnostics = append(diagnostics, diag.Diagnostic{
			Code:     "W_BAD_SAMPLE_INDEX",
			Severity: diag.Warning,
			Message:  fmt.Sprintf("sample index %d exceeds %d", sampleNumber, maxSample),
			Context:  diag.Context{ByteOffset: offset, Sample: sampleNumber},
		})
		sampleNumber = 0
	}

	return tracker.Cell{
		Note:       period,
		Instrument: sampleNumber,
		Effect:     effect,
		Param:      param,
	}, diagnostics
}

func isEmptyCell(cell tracker.Cell) bool {
	return cell.Note == 0 && cell.Instrument == 0 && cell.Effect == 0 && cell.Param == 0
}

func parsePatterns(data []byte, patternCount, channels int) ([]tracker.Pattern, []diag.Diagnostic) {
	return parsePatternsAt(data, patternCount, channels, patternDataOffset, maxSampleNum)
}

func parsePatternsAt(data []byte, patternCount, channels, patternOffset, maxSample int) ([]tracker.Pattern, []diag.Diagnostic) {
	return parsePatternsAtReachable(data, patternCount, channels, patternOffset, maxSample, nil)
}

func parsePatternsAtReachable(data []byte, patternCount, channels, patternOffset, maxSample int, reachable map[int]bool) ([]tracker.Pattern, []diag.Diagnostic) {
	patterns := make([]tracker.Pattern, patternCount)
	var diagnostics []diag.Diagnostic
	for p := 0; p < patternCount; p++ {
		pattern := tracker.Pattern{
			Rows:  patternRows,
			Cells: make([]tracker.Cell, patternRows*channels),
		}
		emitDiagnostics := reachable == nil || reachable[p]
		for row := 0; row < patternRows; row++ {
			for ch := 0; ch < channels; ch++ {
				offset := patternOffset + (p*patternRows+row)*channels*cellSize + ch*cellSize
				cell, cellDiagnostics := decodeCellWithMax(data[offset:offset+cellSize], offset, maxSample)
				pattern.Cells[row*channels+ch] = cell
				if emitDiagnostics {
					diagnostics = append(diagnostics, cellDiagnostics...)
				}
			}
		}
		patterns[p] = pattern
	}
	return patterns, diagnostics
}

func reachablePatterns(orders []int, patternCount int) map[int]bool {
	reachable := make(map[int]bool)
	for _, order := range orders {
		if order >= 0 && order < patternCount {
			reachable[order] = true
		}
	}
	return reachable
}

func badOrder(message string) (int, []diag.Diagnostic, error) {
	return badOrderAt(message, orderTableOffset)
}

func badOrderAt(message string, offset int) (int, []diag.Diagnostic, error) {
	return 0, []diag.Diagnostic{errorDiag("E_BAD_ORDER", message, offset)}, fmt.Errorf("%s", message)
}

func errorDiag(code, message string, offset int) diag.Diagnostic {
	return diag.Diagnostic{
		Code:     code,
		Severity: diag.Error,
		Message:  message,
		Context:  diag.Context{ByteOffset: offset},
	}
}
