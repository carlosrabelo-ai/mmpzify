package sequencer

import (
	"fmt"
	"sort"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

const barTicks = 192

func totalTicks(played []playedRow) int {
	if len(played) == 0 {
		return 0
	}
	last := played[len(played)-1]
	total := last.Tick + last.Ticks
	if total == 0 {
		return 0
	}
	return ((total + barTicks - 1) / barTicks) * barTicks
}

func buildEvents(project *tracker.Project, played []playedRow, total int, opts Options) ([]tracker.ChannelPlan, []diag.Diagnostic, []tracker.Pair, []tracker.TrackAutomation, []tracker.SampleVariant) {
	channels := make([]tracker.ChannelPlan, project.Channels)
	states := make([]channelState, project.Channels)
	noteIndexes := make([]int, project.Channels)
	automation := newAutomationBuilder()
	variants := newVariantBuilder(opts.MaxSampleVariants)
	for i := range channels {
		channels[i].Index = i
		states[i] = newChannelState(i, initialChannelPan(project, i))
		noteIndexes[i] = -1
	}

	efxTimeline := simulateEFx(project, played)
	diagnostics := append([]diag.Diagnostic(nil), efxTimeline.diagnostics...)
	frozenEFx := make(map[int]bool)
	frozenEFxGen := make(map[int]int)
	latestMutation := make(map[int]int)
	var pairs []tracker.Pair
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
			state := &states[channel]

			if cell.Effect == tracker.EffectS3MTremor {
				if !state.lastTremorRow || cell.Param != state.lastTremorParam {
					state.tremorCount = 0
				}
				state.lastTremorParam = cell.Param
				state.lastTremorRow = true
			} else {
				state.lastTremorRow = false
			}

			if cell.Instrument != 0 {
				state.sample = cell.Instrument
				if cell.Note == 0 {
					state.volume = 64
				}
			}

			cellVolumeApplied := false
			if cell.VolumeSet {
				volume := cell.Volume
				if volume < 0 {
					volume = 0
				}
				if volume > 64 {
					volume = 64
				}
				state.volume = volume
				channels[channel].Events = append(channels[channel].Events, tracker.Event{
					Kind:          tracker.EventSetVolume,
					Tick:          row.Tick,
					Channel:       channel,
					Volume:        float64(volume),
					SourcePattern: patternIndex,
					SourceRow:     row.Row,
				})
				cellVolumeApplied = true
			}

			if cell.Effect == 0xE && cell.Param>>4 == 0x5 {
				if state.sample > 0 && state.sample < len(project.Samples) {
					state.detuneOffset = finetuneOffset(cell.Param&0x0F, project.Samples[state.sample].Finetune)
				}
			}
			if cell.Effect == 0x8 {
				state.pan = panLMMS(cell.Param)
			}
			if cell.Effect == 0xE && cell.Param>>4 == 0x8 {
				state.pan = e8xPan(cell.Param & 0x0F)
			}
			if cell.Effect == 0xE && cell.Param>>4 == 0x0 {
				state.filterEnabled = cell.Param&0x0F == 0
			}

			speed := row.Speed
			if speed <= 0 {
				speed = defaultSpeed
			}
			rowTicks := row.Ticks
			if rowTicks <= 0 {
				rowTicks = ticksPerRow
			}

			madeNote := false
			dropOffsetNote := false
			dropDelayNote := false
			var offsetVariant *tracker.Sample
			offsetBytes := 0
			noteTick := row.Tick
			if cell.Effect == 0xE && cell.Param>>4 == 0xD {
				delay := cell.Param & 0x0F
				if delay >= speed {
					dropDelayNote = true
					diagnostics = append(diagnostics, diag.Diagnostic{
						Code:     "W_NOTE_DELAY_DROPPED",
						Severity: diag.Warning,
						Message:  fmt.Sprintf("note delay %d ticks exceeds speed %d", delay, speed),
						Context:  diag.Context{Pattern: patternIndex, Row: row.Row, Channel: channel},
					})
				} else if delay > 0 {
					noteTick = row.Tick + delay*rowTicks/speed
				}
			}
			if cell.Effect == 0x9 && cell.Param != 0 {
				if cell.Note == 0 {
					diagnostics = append(diagnostics, diag.Diagnostic{
						Code:     "W_SAMPLE_OFFSET_IGNORED",
						Severity: diag.Warning,
						Message:  fmt.Sprintf("sample offset %02X has no note", cell.Param),
						Context:  diag.Context{Pattern: patternIndex, Row: row.Row, Channel: channel},
					})
				} else {
					sampleIndex := cell.Instrument
					if sampleIndex == 0 {
						sampleIndex = state.sample
					}
					if sampleIndex > 0 && sampleIndex < len(project.Samples) {
						offsetBytes = sampleOffsetBytes(cell.Param)
						variant, offsetDiagnostics := sampleOffsetVariant(&project.Samples[sampleIndex], offsetBytes)
						diagnostics = append(diagnostics, offsetDiagnostics...)
						if variant == nil {
							dropOffsetNote = true
						} else {
							offsetVariant = variant
						}
					}
				}
			}
			if cell.Note != 0 && !dropOffsetNote && !dropDelayNote {
				notePeriod := cell.Note
				skipNote := false
				if cell.Effect == 0x3 || cell.Effect == 0x5 {
					if cell.Instrument == 0 && state.noteActive {
						skipNote = true
						state.targetPeriod = cell.Note
					} else if state.period > 0 {
						notePeriod = state.period
					}
				}
				if !skipNote {
					event, ok, noteDiagnostics := makeNoteEvent(project, state, cell.Instrument, notePeriod, noteTick, patternIndex, row.Row)
					diagnostics = append(diagnostics, noteDiagnostics...)
					if ok {
						event.Offset = 0
						event.Filtered = state.filterEnabled
						event.Mutation = 0
						desiredGen := efxTimeline.generationAt(event.Sample, event.Tick)
						if frozenEFx[event.Sample] {
							desiredGen = frozenEFxGen[event.Sample]
						}
						baseSample := project.Samples[event.Sample]
						hasVariant := false
						if desiredGen > 0 {
							baseSample = efxTimeline.snapshot(project.Samples[event.Sample], event.Sample, desiredGen)
							event.Mutation = desiredGen
							hasVariant = true
						}
						if offsetVariant != nil {
							event.Offset = offsetBytes
							if desiredGen > 0 {
								if offsetSnapshot, _ := sampleOffsetVariant(&baseSample, offsetBytes); offsetSnapshot != nil {
									baseSample = *offsetSnapshot
								} else {
									baseSample = *offsetVariant
								}
							} else {
								baseSample = *offsetVariant
							}
							hasVariant = true
						}
						if event.Filtered {
							baseSample = filterSample(baseSample)
							hasVariant = true
						}
						if hasVariant {
							if added, limited := variants.addVariant(channel, event.Sample, event.Offset, event.Filtered, event.Mutation, &baseSample); !added && limited {
								message := fmt.Sprintf("sample %d offset %d ignored (limit %d)", event.Sample, event.Offset, variants.limit)
								if event.Mutation > 0 {
									message = fmt.Sprintf("sample %d mutation snapshot %d ignored (limit %d)", event.Sample, desiredGen, variants.limit)
									latest := latestMutation[event.Sample]
									event.Mutation = latest
									baseSample = efxTimeline.snapshot(project.Samples[event.Sample], event.Sample, latest)
									if event.Offset > 0 && offsetVariant != nil {
										if resliced, _ := sampleOffsetVariant(&baseSample, event.Offset); resliced != nil {
											baseSample = *resliced
										} else {
											event.Offset = 0
										}
									}
									if event.Filtered {
										baseSample = filterSample(baseSample)
									}
									if addedFallback, limitedFallback := variants.addVariant(channel, event.Sample, event.Offset, event.Filtered, event.Mutation, &baseSample); !addedFallback && limitedFallback {
										if event.Filtered {
											event.Filtered = false
											baseSample = efxTimeline.snapshot(project.Samples[event.Sample], event.Sample, latest)
											if event.Offset > 0 && offsetVariant != nil {
												if resliced, _ := sampleOffsetVariant(&baseSample, event.Offset); resliced != nil {
													baseSample = *resliced
												} else {
													event.Offset = 0
												}
											}
											if added2, limited2 := variants.addVariant(channel, event.Sample, event.Offset, false, event.Mutation, &baseSample); !added2 && limited2 {
												event.Offset = 0
												event.Mutation = 0
												baseSample = project.Samples[event.Sample]
											}
										} else {
											event.Offset = 0
											event.Mutation = 0
											baseSample = project.Samples[event.Sample]
										}
									}
									frozenEFx[event.Sample] = true
									frozenEFxGen[event.Sample] = latest
								} else if event.Filtered {
									message = fmt.Sprintf("sample %d filtered variant ignored (limit %d)", event.Sample, variants.limit)
									event.Filtered = false
									baseSample = project.Samples[event.Sample]
									if offsetVariant != nil {
										baseSample = *offsetVariant
									}
									if addedUnfiltered, limitedUnfiltered := variants.addVariant(channel, event.Sample, event.Offset, false, 0, &baseSample); !addedUnfiltered && limitedUnfiltered {
										event.Offset = 0
										baseSample = project.Samples[event.Sample]
									}
								} else {
									event.Offset = 0
									baseSample = project.Samples[event.Sample]
								}
								diagnostics = append(diagnostics, diag.Diagnostic{
									Code:     "W_SAMPLE_VARIANT_LIMIT",
									Severity: diag.Warning,
									Message:  message,
									Context:  diag.Context{Pattern: patternIndex, Row: row.Row, Channel: channel, Sample: event.Sample},
								})
							} else if event.Mutation > latestMutation[event.Sample] {
								latestMutation[event.Sample] = event.Mutation
							}
						}
						channels[channel].Events = append(channels[channel].Events, event)
						noteIndexes[channel] = len(channels[channel].Events) - 1
						pairs = appendPair(pairs, tracker.Pair{
							Channel: channel, Sample: event.Sample, Offset: event.Offset,
							Filtered: event.Filtered, Mutation: event.Mutation,
						})
						madeNote = true
					}
				}
			}

			if cellVolumeApplied && noteIndexes[channel] >= 0 {
				automation.amp(&channels[channel].Events[noteIndexes[channel]], row.Tick, state.volume, 1)
			}

			if cell.Effect == 0 && cell.Param != 0 && state.noteActive && state.period > 0 && noteIndexes[channel] >= 0 {
				event := &channels[channel].Events[noteIndexes[channel]]
				points := arpeggioDetunes(event.Detune, cell.Param>>4, cell.Param&0x0F, speed)
				applyDetunePoints(event, points, row.Tick, rowTicks, speed)
			}
			if cell.Effect != 0 || cell.Param != 0 {
				periods, pitchDiagnostics := dispatchPitch(state, cell.Effect, cell.Param, speed, cell.Note, patternIndex, row.Row, channel)
				diagnostics = append(diagnostics, pitchDiagnostics...)
				if len(periods) > 0 && noteIndexes[channel] >= 0 {
					event := &channels[channel].Events[noteIndexes[channel]]
					prog := 1
					if state.glissando && (cell.Effect == 0x3 || cell.Effect == 0x5) {
						prog = 0
					}
					applyPitchPoints(event, periods, row.Tick, rowTicks, speed, prog)
				}
			}

			switch cell.Effect {
			case 0xC:
				volume := cell.Param
				if volume > 64 {
					volume = 64
					diagnostics = append(diagnostics, diag.Diagnostic{
						Code:     "W_VOLUME_CLAMPED",
						Severity: diag.Warning,
						Message:  fmt.Sprintf("volume %d clamped to 64", cell.Param),
						Context:  diag.Context{Pattern: patternIndex, Row: row.Row, Channel: channel},
					})
				}
				state.volume = volume
				channels[channel].Events = append(channels[channel].Events, tracker.Event{
					Kind:          tracker.EventSetVolume,
					Tick:          row.Tick,
					Channel:       channel,
					Volume:        float64(volume),
					SourcePattern: patternIndex,
					SourceRow:     row.Row,
				})
				if noteIndexes[channel] >= 0 {
					automation.amp(&channels[channel].Events[noteIndexes[channel]], row.Tick, volume, 0)
				}
			case 0xA, 0x5, 0x6:
				if noteIndexes[channel] >= 0 && cell.Param != 0 {
					event := &channels[channel].Events[noteIndexes[channel]]
					automation.amp(event, row.Tick, state.volume, 1)
					for tick := 1; tick < speed; tick++ {
						state.volume, _ = volumeSlide(state.volume, cell.Param)
						automation.amp(event, row.Tick+tick*rowTicks/speed, state.volume, 1)
					}
				}
			case 0x7:
				if noteIndexes[channel] >= 0 {
					effective := effectParam(state, 0x7, cell.Param)
					if effective != 0 {
						event := &channels[channel].Events[noteIndexes[channel]]
						automation.amp(event, row.Tick, state.volume, 1)
						for tick := 1; tick < speed; tick++ {
							volume := tremoloTick(state, effective>>4, effective&0x0F, tick)
							automation.amp(event, row.Tick+tick*rowTicks/speed, volume, 1)
						}
					}
				}
			case 0xE:
				sub := cell.Param >> 4
				if (sub == 0xA || sub == 0xB) && noteIndexes[channel] >= 0 {
					state.volume = fineVolume(state.volume, cell.Param)
					automation.amp(&channels[channel].Events[noteIndexes[channel]], row.Tick, state.volume, 1)
				}
				if sub == 0x8 && !madeNote && noteIndexes[channel] >= 0 {
					automation.pan(&channels[channel].Events[noteIndexes[channel]], row.Tick, state.pan, 0)
				}
				if sub == 0xC && noteIndexes[channel] >= 0 {
					cut := cell.Param & 0x0F
					if cut < speed {
						event := &channels[channel].Events[noteIndexes[channel]]
						event.Cut = true
						event.CutTick = row.Tick + cut*rowTicks/speed
						if automation.hasAmp(event) {
							automation.amp(event, event.CutTick, 0, 0)
						}
					}
				}
				if sub == 0x9 && noteIndexes[channel] >= 0 {
					every := cell.Param & 0x0F
					if every >= speed {
						diagnostics = append(diagnostics, diag.Diagnostic{
							Code:     "W_RETRIGGER_OUT_OF_ROW",
							Severity: diag.Warning,
							Message:  fmt.Sprintf("retrigger every %d ticks exceeds speed %d", every, speed),
							Context:  diag.Context{Pattern: patternIndex, Row: row.Row, Channel: channel},
						})
					} else if every > 0 {
						base := channels[channel].Events[noteIndexes[channel]]
						for tick := every; tick < speed; tick += every {
							retrigger := base
							retrigger.Tick = row.Tick + tick*rowTicks/speed
							retrigger.Duration = 0
							retrigger.Cut = false
							retrigger.CutTick = 0
							retrigger.DetunePoints = nil
							retrigger.Volume = float64(state.volume)
							retrigger.SourcePattern = patternIndex
							retrigger.SourceRow = row.Row
							channels[channel].Events = append(channels[channel].Events, retrigger)
							noteIndexes[channel] = len(channels[channel].Events) - 1
						}
					}
				}
			case tracker.EffectS3MTremor:
				if state.noteActive && noteIndexes[channel] >= 0 {
					x := cell.Param >> 4
					y := cell.Param & 0x0F
					cycle := x + y + 2
					event := &channels[channel].Events[noteIndexes[channel]]
					for tick := 0; tick < speed; tick++ {
						phase := state.tremorCount % cycle
						volume := state.volume
						if phase < y+1 {
							volume = 0
						}
						automation.amp(event, row.Tick+tick*rowTicks/speed, volume, 0)
						state.tremorCount++
					}
				}
			case tracker.EffectS3MRetrigger:
				x := cell.Param >> 4
				y := cell.Param & 0x0F
				if y != 0 && state.noteActive && noteIndexes[channel] >= 0 {
					base := channels[channel].Events[noteIndexes[channel]]
					for tick := y; tick < speed; tick += y {
						state.volume = s3mRetriggerVolume(state.volume, x)
						retrigger := base
						retrigger.Tick = row.Tick + tick*rowTicks/speed
						retrigger.Volume = float64(state.volume)
						retrigger.Duration = 0
						retrigger.Cut = false
						retrigger.CutTick = 0
						retrigger.DetunePoints = nil
						channels[channel].Events = append(channels[channel].Events, retrigger)
						noteIndexes[channel] = len(channels[channel].Events) - 1
					}
				}
			case tracker.EffectS3MTremolo:
				x := cell.Param >> 4
				y := cell.Param & 0x0F
				if state.noteActive && noteIndexes[channel] >= 0 && (x != 0 || y != 0) {
					event := &channels[channel].Events[noteIndexes[channel]]
					automation.amp(event, row.Tick, state.volume, 1)
					step := 4 * x
					depth := 4 * y
					for tick := 1; tick < speed; tick++ {
						state.tremoloPos = (state.tremoloPos + step) & 0x3F
						delta := waveValue(state.tremoloWaveform, state.tremoloPos, state.index) * depth / 64
						volume := clampVolume(state.volume + delta)
						automation.amp(event, row.Tick+tick*rowTicks/speed, volume, 1)
					}
				}
			case 0x8:
				channels[channel].Events = append(channels[channel].Events, tracker.Event{
					Kind:          tracker.EventSetPan,
					Tick:          row.Tick,
					Channel:       channel,
					Pan:           state.pan,
					SourcePattern: patternIndex,
					SourceRow:     row.Row,
				})
				if !madeNote && noteIndexes[channel] >= 0 {
					automation.pan(&channels[channel].Events[noteIndexes[channel]], row.Tick, state.pan, 0)
				}
			}
		}
	}

	for channel := range channels {
		events := channels[channel].Events
		for i := range events {
			if events[i].Kind != tracker.EventNoteOn {
				continue
			}
			end := total
			for j := i + 1; j < len(events); j++ {
				if events[j].Kind == tracker.EventNoteOn && events[j].Tick >= events[i].Tick {
					end = events[j].Tick
					break
				}
			}
			duration := end - events[i].Tick
			if events[i].Cut {
				duration = events[i].CutTick - events[i].Tick
			}
			if duration < 1 {
				duration = 1
			}
			events[i].Duration = duration
		}
	}

	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].Channel != pairs[j].Channel {
			return pairs[i].Channel < pairs[j].Channel
		}
		if pairs[i].Sample != pairs[j].Sample {
			return pairs[i].Sample < pairs[j].Sample
		}
		if pairs[i].Offset != pairs[j].Offset {
			return pairs[i].Offset < pairs[j].Offset
		}
		if pairs[i].Filtered != pairs[j].Filtered {
			return !pairs[i].Filtered
		}
		return pairs[i].Mutation < pairs[j].Mutation
	})
	return channels, diagnostics, pairs, automation.build(), variants.build()
}

func makeNoteEvent(project *tracker.Project, state *channelState, sample, period, tick, patternIndex, row int) (tracker.Event, bool, []diag.Diagnostic) {
	if sample == 0 {
		sample = state.sample
	}
	if sample <= 0 || sample >= len(project.Samples) {
		return tracker.Event{}, false, []diag.Diagnostic{{
			Code:     "W_NOTE_WITHOUT_SAMPLE",
			Severity: diag.Warning,
			Message:  fmt.Sprintf("note at pattern %d row %d has no sample", patternIndex, row),
			Context:  diag.Context{Pattern: patternIndex, Row: row, Channel: state.index},
		}}
	}

	if period == 0 {
		period = state.period
	}
	if period == 0 {
		return tracker.Event{}, false, []diag.Diagnostic{{
			Code:     "W_NOTE_WITHOUT_PERIOD",
			Severity: diag.Warning,
			Message:  fmt.Sprintf("note at pattern %d row %d has no period", patternIndex, row),
			Context:  diag.Context{Pattern: patternIndex, Row: row, Channel: state.index},
		}}
	}

	state.sample = sample
	state.period = period
	state.slidePeriod = 0
	state.noteActive = true

	key, detune, clamped := applyDetune(pitchFromPeriod(period) + state.detuneOffset)
	var diagnostics []diag.Diagnostic
	if clamped {
		diagnostics = append(diagnostics, diag.Diagnostic{
			Code:     "W_DETUNE_CLAMPED",
			Severity: diag.Warning,
			Message:  fmt.Sprintf("note at pattern %d row %d detune clamped", patternIndex, row),
			Context:  diag.Context{Pattern: patternIndex, Row: row, Channel: state.index},
		})
	}
	state.noteKey = key
	state.noteDetune = detune
	state.noteStart = tick

	return tracker.Event{
		Kind:          tracker.EventNoteOn,
		Tick:          tick,
		Channel:       state.index,
		Sample:        sample,
		Offset:        0,
		Filtered:      state.filterEnabled,
		Period:        period,
		Key:           key,
		Detune:        detune,
		Volume:        float64(state.volume),
		Pan:           state.pan,
		SampleVolume:  float64(project.Samples[sample].Volume),
		SourcePattern: patternIndex,
		SourceRow:     row,
	}, true, diagnostics
}

func appendPair(pairs []tracker.Pair, pair tracker.Pair) []tracker.Pair {
	for _, existing := range pairs {
		if existing == pair {
			return pairs
		}
	}
	return append(pairs, pair)
}

func hasError(diagnostics []diag.Diagnostic) bool {
	for _, diagnostic := range diagnostics {
		if diagnostic.Severity == diag.Error {
			return true
		}
	}
	return false
}
