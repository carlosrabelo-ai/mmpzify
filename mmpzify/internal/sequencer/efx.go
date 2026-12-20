package sequencer

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

var funkTable = [16]int{0, 5, 6, 7, 8, 10, 11, 13, 16, 19, 22, 26, 32, 43, 64, 128}

type efxStep struct {
	Gen         int
	Tick        int
	FrameOffset int
	FrameSize   int
}

type efxTimeline struct {
	steps       map[int][]efxStep
	diagnostics []diag.Diagnostic
}

func efxAccumulate(accumulator, speed int) (int, bool) {
	if speed <= 0 || speed >= len(funkTable) {
		return accumulator, false
	}
	accumulator = (accumulator + funkTable[speed]) & 0xFF
	if accumulator&0x80 != 0 {
		return 0, true
	}
	return accumulator, false
}

func invertFrame(pcm []byte, byteOffset, frameSize int) {
	if byteOffset < 0 || frameSize <= 0 || byteOffset+frameSize > len(pcm) {
		return
	}
	for i := byteOffset; i < byteOffset+frameSize; i++ {
		pcm[i] ^= 0xFF
	}
}

func simulateEFx(project *tracker.Project, played []playedRow) efxTimeline {
	timeline := efxTimeline{steps: make(map[int][]efxStep)}
	if project == nil || project.Channels <= 0 {
		return timeline
	}
	channelSample := make([]int, project.Channels)
	efxSpeed := make([]int, project.Channels)
	efxAccumulator := make([]int, project.Channels)
	efxCursor := make([]int, project.Channels)
	warnedNoLoop := make([]bool, project.Channels)
	workingPCM := make(map[int][]byte)
	generations := make(map[int]int)

	for _, row := range played {
		if row.Order < 0 || row.Order >= len(project.Orders) {
			continue
		}
		patternIndex := project.Orders[row.Order]
		if patternIndex < 0 || patternIndex >= len(project.Patterns) {
			continue
		}
		pattern := project.Patterns[patternIndex]
		for channel := 0; channel < project.Channels; channel++ {
			index := row.Row*project.Channels + channel
			if index >= len(pattern.Cells) {
				break
			}
			cell := pattern.Cells[index]
			if cell.Instrument != 0 {
				channelSample[channel] = cell.Instrument
				efxCursor[channel] = 0
			}
			if cell.Effect == 0xE && cell.Param>>4 == 0xF {
				efxSpeed[channel] = cell.Param & 0x0F
			}
		}
		speed := row.Speed
		if speed <= 0 {
			speed = defaultSpeed
		}
		rowTicks := row.Ticks
		if rowTicks <= 0 {
			rowTicks = ticksPerRow
		}
		for tick := 0; tick < speed; tick++ {
			for channel := 0; channel < project.Channels; channel++ {
				if efxSpeed[channel] <= 0 {
					continue
				}
				accumulator, step := efxAccumulate(efxAccumulator[channel], efxSpeed[channel])
				efxAccumulator[channel] = accumulator
				if !step {
					continue
				}
				sampleIndex := channelSample[channel]
				if sampleIndex <= 0 || sampleIndex >= len(project.Samples) {
					if !warnedNoLoop[channel] {
						warnedNoLoop[channel] = true
						timeline.diagnostics = append(timeline.diagnostics, diag.Diagnostic{
							Code:     "W_EFX_NO_LOOP",
							Severity: diag.Warning,
							Message:  fmt.Sprintf("channel %d has no loop for EFx", channel),
							Context:  diag.Context{Pattern: patternIndex, Row: row.Row, Channel: channel},
						})
					}
					continue
				}
				sample := project.Samples[sampleIndex]
				bytesPerSample := sample.BitDepth / 8
				if bytesPerSample <= 0 {
					bytesPerSample = 1
				}
				channels := sample.Channels
				if channels <= 0 {
					channels = 1
				}
				frameSize := bytesPerSample * channels
				if !sample.LoopEnabled || sample.LoopLength <= 0 || sample.LoopStart < 0 ||
					len(sample.PCM) < frameSize || (sample.LoopStart+sample.LoopLength)*frameSize > len(sample.PCM) {
					if !warnedNoLoop[channel] {
						warnedNoLoop[channel] = true
						timeline.diagnostics = append(timeline.diagnostics, diag.Diagnostic{
							Code:     "W_EFX_NO_LOOP",
							Severity: diag.Warning,
							Message:  fmt.Sprintf("channel %d sample %d has no loop for EFx", channel, sampleIndex),
							Context:  diag.Context{Pattern: patternIndex, Row: row.Row, Channel: channel, Sample: sampleIndex},
						})
					}
					continue
				}
				pcm := workingPCM[sampleIndex]
				if pcm == nil {
					pcm = append([]byte(nil), sample.PCM...)
					workingPCM[sampleIndex] = pcm
				}
				efxCursor[channel] = (efxCursor[channel] + 1) % sample.LoopLength
				frameIndex := sample.LoopStart + efxCursor[channel]
				byteOffset := frameIndex * frameSize
				invertFrame(pcm, byteOffset, frameSize)
				generations[sampleIndex]++
				tickPosition := row.Tick + tick*rowTicks/speed
				timeline.steps[sampleIndex] = append(timeline.steps[sampleIndex], efxStep{
					Gen: generations[sampleIndex], Tick: tickPosition,
					FrameOffset: byteOffset, FrameSize: frameSize,
				})
			}
		}
	}
	return timeline
}

func (t efxTimeline) generationAt(sampleIndex, tick int) int {
	generation := 0
	for _, step := range t.steps[sampleIndex] {
		if step.Tick > tick {
			break
		}
		generation = step.Gen
	}
	return generation
}

func (t efxTimeline) snapshot(sample tracker.Sample, sampleIndex, generation int) tracker.Sample {
	out := sample
	if generation <= 0 {
		return out
	}
	pcm := append([]byte(nil), sample.PCM...)
	for _, step := range t.steps[sampleIndex] {
		if step.Gen > generation {
			break
		}
		invertFrame(pcm, step.FrameOffset, step.FrameSize)
	}
	out.PCM = pcm
	out.Length = len(pcm)
	sum := sha256.Sum256(pcm)
	out.SHA256 = hex.EncodeToString(sum[:])
	return out
}
