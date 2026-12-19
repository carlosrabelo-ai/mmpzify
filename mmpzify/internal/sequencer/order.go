package sequencer

import (
	"fmt"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

const (
	defaultMaxRows = 1_000_000
	patternRows    = 64
	maxBreakRow    = 63
)

type playedRow struct {
	Order     int
	Row       int
	GlobalRow int
	Delay     int
	Tick      int
	Ticks     int
	Speed     int
}

type loopState struct {
	startRow int
	count    int
}

func simulateOrder(project *tracker.Project, opts Options) ([]playedRow, []diag.Diagnostic) {
	if project == nil || project.SongLength == 0 {
		return nil, nil
	}

	maxRows := opts.MaxRows
	if maxRows <= 0 {
		maxRows = defaultMaxRows
	}

	var played []playedRow
	var diagnostics []diag.Diagnostic
	orderIndex := 0
	row := 0
	globalRow := 0
	lastOrder := -1
	visited := make(map[[2]int]struct{})
	loops := make([]loopState, project.Channels)
	for i := range loops {
		loops[i].startRow = -1
	}

	for {
		if globalRow >= maxRows {
			diagnostics = append(diagnostics, diag.Diagnostic{
				Code:     "E_ROW_LIMIT",
				Severity: diag.Error,
				Message:  fmt.Sprintf("row limit %d exceeded", maxRows),
				Context:  diag.Context{Pattern: orderIndex, Row: row},
			})
			return played, diagnostics
		}
		if orderIndex >= project.SongLength {
			return played, diagnostics
		}
		if orderIndex != lastOrder {
			for i := range loops {
				loops[i] = loopState{startRow: -1}
			}
			lastOrder = orderIndex
		}

		patternIndex := project.Orders[orderIndex]
		switch {
		case patternIndex == 0xFF:
			return played, diagnostics
		case patternIndex == 0xFE:
			if project.Format != tracker.FormatS3M {
				diagnostics = append(diagnostics, diag.Diagnostic{
					Code:     "W_BAD_ORDER_ENTRY",
					Severity: diag.Warning,
					Message:  fmt.Sprintf("order %d skips with 0xFE", orderIndex),
					Context:  diag.Context{Pattern: orderIndex, Row: row},
				})
			}
			orderIndex++
			row = 0
			continue
		case patternIndex >= len(project.Patterns):
			diagnostics = append(diagnostics, diag.Diagnostic{
				Code:     "W_ORDER_OOB",
				Severity: diag.Warning,
				Message:  fmt.Sprintf("order %d references pattern %d", orderIndex, patternIndex),
				Context:  diag.Context{Pattern: orderIndex, Row: row},
			})
			return played, diagnostics
		}

		pattern := project.Patterns[patternIndex]
		if row >= pattern.Rows {
			return played, diagnostics
		}
		played = append(played, playedRow{
			Order:     orderIndex,
			Row:       row,
			GlobalRow: globalRow,
			Delay:     rowDelay(project, pattern, row),
		})
		visited[[2]int{orderIndex, row}] = struct{}{}

		nextOrder, nextRow, jump, stop, rowDiagnostics := rowJump(project, pattern, row, orderIndex, opts, loops)
		diagnostics = append(diagnostics, rowDiagnostics...)
		globalRow++
		if stop {
			return played, diagnostics
		}
		if jump {
			if hasPositionJump(project, pattern, row) {
				if _, seen := visited[[2]int{nextOrder, nextRow}]; seen {
					diagnostics = append(diagnostics, diag.Diagnostic{
						Code:     "W_SONG_LOOP",
						Severity: diag.Warning,
						Message:  fmt.Sprintf("song loop at jump to order %d row %d", nextOrder, nextRow),
						Context:  diag.Context{Pattern: orderIndex, Row: row},
					})
					return played, diagnostics
				}
			}
			orderIndex = nextOrder
			row = nextRow
			continue
		}

		row++
		if row >= pattern.Rows {
			row = 0
			orderIndex++
		}
	}
}

func hasPositionJump(project *tracker.Project, pattern tracker.Pattern, row int) bool {
	for channel := 0; channel < project.Channels; channel++ {
		index := row*project.Channels + channel
		if index >= len(pattern.Cells) {
			break
		}
		effect := pattern.Cells[index].Effect
		if effect == 0xB || effect == 0xD {
			return true
		}
	}
	return false
}

func rowDelay(project *tracker.Project, pattern tracker.Pattern, row int) int {
	for channel := 0; channel < project.Channels; channel++ {
		index := row*project.Channels + channel
		if index >= len(pattern.Cells) {
			break
		}
		cell := pattern.Cells[index]
		if cell.Effect == 0xE && cell.Param >= 0xE0 && cell.Param <= 0xEF {
			return cell.Param - 0xE0 + 1
		}
	}
	return 1
}

func rowJump(project *tracker.Project, pattern tracker.Pattern, row, orderIndex int, opts Options, loops []loopState) (int, int, bool, bool, []diag.Diagnostic) {
	var bParam, dParam int
	bCount, dCount := 0, 0
	for channel := 0; channel < project.Channels; channel++ {
		index := row*project.Channels + channel
		if index >= len(pattern.Cells) {
			break
		}
		cell := pattern.Cells[index]
		switch cell.Effect {
		case 0xB:
			bCount++
			if bCount == 1 {
				bParam = cell.Param
			}
		case 0xD:
			dCount++
			if dCount == 1 {
				dParam = cell.Param
			}
		}
	}

	var diagnostics []diag.Diagnostic
	if bCount > 1 || dCount > 1 {
		diagnostics = append(diagnostics, diag.Diagnostic{
			Code:     "W_MULTIPLE_JUMPS",
			Severity: diag.Warning,
			Message:  "multiple Bxx/Dxx effects on one row",
			Context:  diag.Context{Pattern: orderIndex, Row: row},
		})
	}

	hasB := bCount > 0
	hasD := dCount > 0
	if !hasB && !hasD {
		for channel := 0; channel < project.Channels; channel++ {
			index := row*project.Channels + channel
			if index >= len(pattern.Cells) {
				break
			}
			cell := pattern.Cells[index]
			if cell.Effect != 0xE {
				continue
			}
			switch {
			case cell.Param == 0x60:
				if loops[channel].startRow != row {
					loops[channel] = loopState{startRow: row}
				}
			case cell.Param > 0x60 && cell.Param <= 0x6F && loops[channel].startRow >= 0:
				if loops[channel].count < cell.Param-0x60 {
					loops[channel].count++
					return orderIndex, loops[channel].startRow, true, false, diagnostics
				}
			}
		}
		return 0, 0, false, false, diagnostics
	}

	targetOrder := orderIndex
	targetRow := 0
	if hasB {
		targetOrder = bParam
	}
	if hasD {
		targetRow = (dParam>>4)*10 + (dParam & 0x0F)
		if targetRow > maxBreakRow {
			diagnostics = append(diagnostics, diag.Diagnostic{
				Code:     "W_BAD_BREAK_ROW",
				Severity: diag.Warning,
				Message:  fmt.Sprintf("break row %d clamped to %d", targetRow, maxBreakRow),
				Context:  diag.Context{Pattern: orderIndex, Row: row},
			})
			targetRow = maxBreakRow
		}
	}
	if !hasB && hasD {
		targetOrder = orderIndex + 1
		if targetOrder >= project.SongLength {
			if opts.DXXWrap {
				targetOrder = 0
			} else {
				diagnostics = append(diagnostics, diag.Diagnostic{
					Code:     "W_ORDER_OOB",
					Severity: diag.Warning,
					Message:  fmt.Sprintf("Dxx on last order %d", orderIndex),
					Context:  diag.Context{Pattern: orderIndex, Row: row},
				})
				return 0, 0, false, true, diagnostics
			}
		}
	}

	if targetOrder < 0 || targetOrder >= project.SongLength {
		diagnostics = append(diagnostics, diag.Diagnostic{
			Code:     "W_ORDER_OOB",
			Severity: diag.Warning,
			Message:  fmt.Sprintf("jump target order %d outside 0..%d", targetOrder, project.SongLength-1),
			Context:  diag.Context{Pattern: orderIndex, Row: row},
		})
		return 0, 0, false, true, diagnostics
	}

	return targetOrder, targetRow, true, false, diagnostics
}
