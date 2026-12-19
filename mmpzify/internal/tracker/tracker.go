package tracker

// Format identifies a tracker input format.
type Format string

const FormatMOD Format = "mod"

const (
	ReferenceRate   = 8287.14
	KeyOffset       = 57
	ReferencePeriod = 428
	MaxDetuning     = 60.0
)

// Project is the parsed tracker module.
type Project struct {
	Format       Format
	SourcePath   string
	SourceSHA256 string
	Title        string
	Channels     int
	SongLength   int
	Restart      int
	Orders       []int
	Patterns     []Pattern
	Samples      []Sample
	Metadata     map[string]string
}

// Pattern is a fixed-height grid of tracker cells.
type Pattern struct {
	Rows  int
	Cells []Cell
}

// Cell is one tracker pattern cell.
type Cell struct {
	Note       int
	Instrument int
	Effect     int
	Param      int
}

// Sample is a tracker sample header and optional PCM payload.
type Sample struct {
	Index       int
	Name        string
	Length      int
	PCM         []byte
	BitDepth    int
	Channels    int
	Rate        int
	LoopStart   int
	LoopLength  int
	LoopEnabled bool
	Volume      int
	Pan         int
	Finetune    int
	SHA256      string
}
