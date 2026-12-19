package mod

import "github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"

const (
	fifteenSampleCount       = 15
	fifteenChannels          = 4
	fifteenHeaderSize        = 0x258
	fifteenSampleHeaderBase  = 0x14
	fifteenSampleHeaderSize  = 30
	fifteenSongLengthOffset  = 0x1D6
	fifteenRestartOffset     = 0x1D7
	fifteenOrderTableOffset  = 0x1D8
	fifteenPatternDataOffset = 0x258
)

type layoutInfo struct {
	fifteen           bool
	sampleHeaderBase  int
	sampleCount       int
	samplesLen        int
	maxSample         int
	songLengthOffset  int
	restartOffset     int
	orderTableOffset  int
	patternDataOffset int
}

var (
	layout31 = layoutInfo{
		sampleHeaderBase:  sampleHeaderBase,
		sampleCount:       sampleCount,
		samplesLen:        sampleCount + 1,
		maxSample:         maxSampleNum,
		songLengthOffset:  songLengthOffset,
		restartOffset:     restartOffset,
		orderTableOffset:  orderTableOffset,
		patternDataOffset: patternDataOffset,
	}
	layout15 = layoutInfo{
		fifteen:           true,
		sampleHeaderBase:  fifteenSampleHeaderBase,
		sampleCount:       fifteenSampleCount,
		samplesLen:        fifteenSampleCount + 1,
		maxSample:         fifteenSampleCount,
		songLengthOffset:  fifteenSongLengthOffset,
		restartOffset:     fifteenRestartOffset,
		orderTableOffset:  fifteenOrderTableOffset,
		patternDataOffset: fifteenPatternDataOffset,
	}
)

func detectLayout(data []byte, opts Options) (layoutInfo, int, []diag.Diagnostic, error) {
	rawMagic := data[magicOffset : magicOffset+4]
	if opts.AssumeChannels != 0 {
		if opts.AssumeChannels < 1 || opts.AssumeChannels > maxChannels {
			ch, diagnostics, err := badChannels(opts.AssumeChannels, 0)
			return layoutInfo{}, ch, diagnostics, err
		}
		if isSupported31Magic(rawMagic) || string(rawMagic) == "FLT8" {
			return layout31, opts.AssumeChannels, nil, nil
		}
		if detects15Sample(data) {
			return layout15, opts.AssumeChannels, nil, nil
		}
		return layout31, opts.AssumeChannels, nil, nil
	}

	if isSupported31Magic(rawMagic) {
		channels, diagnostics, err := channelsFromMagic(rawMagic)
		return layout31, channels, diagnostics, err
	}
	if string(rawMagic) == "FLT8" {
		ch, diagnostics, err := unsupportedLayout()
		return layoutInfo{}, ch, diagnostics, err
	}
	if detects15Sample(data) {
		return layout15, fifteenChannels, nil, nil
	}
	channels, diagnostics, err := channelsFromMagic(rawMagic)
	return layoutInfo{}, channels, diagnostics, err
}

func isSupported31Magic(magic []byte) bool {
	_, _, err := channelsFromMagic(magic)
	return err == nil
}

// Has31SampleMagic reports whether data has a supported 31-sample magic or FLT8 at its MOD magic offset.
func Has31SampleMagic(data []byte) bool {
	if len(data) < patternDataOffset {
		return false
	}
	magic := data[magicOffset:patternDataOffset]
	return isSupported31Magic(magic) || string(magic) == "FLT8"
}

func detects15Sample(data []byte) bool {
	if len(data) < fifteenHeaderSize {
		return false
	}
	songLength := int(data[fifteenSongLengthOffset])
	if songLength < 1 || songLength > 128 {
		return false
	}
	rawOrders := data[fifteenOrderTableOffset : fifteenOrderTableOffset+128]
	allPatterns := patternCount(rawOrders)
	if allPatterns < 1 || allPatterns > maxPatterns {
		return false
	}
	patternSize := patternRows * fifteenChannels * cellSize
	if fifteenPatternDataOffset+allPatterns*patternSize <= len(data) {
		return true
	}
	playedPatterns := patternCount(rawOrders[:songLength])
	if playedPatterns < 1 || playedPatterns > maxPatterns {
		return false
	}
	return fifteenPatternDataOffset+playedPatterns*patternSize <= len(data)
}
