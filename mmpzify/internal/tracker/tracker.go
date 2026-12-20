package tracker

// Format identifies a tracker input format.
type Format string

const FormatMOD Format = "mod"
const FormatS3M Format = "s3m"

const (
	ReferenceRate   = 8287.14
	KeyOffset       = 57
	ReferencePeriod = 428
	MaxDetuning     = 60.0
)

const (
	EffectS3MTremor      = 0x11
	EffectS3MRetrigger   = 0x12
	EffectS3MTremolo     = 0x13
	EffectS3MFineVibrato = 0x14
)

// Project is the parsed tracker module.
type Project struct {
	Format       Format
	SourcePath   string
	SourceSHA256 string
	Title        string
	Channels     int
	ChannelPan   []int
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
	Volume     int
	VolumeSet  bool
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

// Plan is the flattened, format-independent sequence of channel events.
type Plan struct {
	Project    *Project
	Channels   []ChannelPlan
	Tempo      []TempoPoint
	Automation []TrackAutomation
	Variants   []SampleVariant
	TotalTicks int
	UsedPairs  []Pair
}

// SampleVariant is a derived sample used by one channel/sample/offset/filter/mutation combination.
type SampleVariant struct {
	Channel  int
	Sample   int
	Offset   int
	Filtered bool
	Mutation int
	Data     Sample
}

// Pair is a resolved channel/sample/offset/filter/mutation combination.
type Pair struct {
	Channel  int
	Sample   int
	Offset   int
	Filtered bool
	Mutation int
}

// ChannelPlan is the monotonic event list for one channel.
type ChannelPlan struct {
	Index  int
	Events []Event
}

// EventKind identifies a plan event.
type EventKind int

const (
	EventNoteOn EventKind = iota
	EventSetVolume
	EventSetPan
)

// Event is one timed change on a channel.
type Event struct {
	Kind          EventKind
	Tick          int
	Channel       int
	Sample        int
	Offset        int
	Filtered      bool
	Mutation      int
	Period        int
	Key           int
	Detune        float64
	DetunePoints  []DetunePoint
	Volume        float64
	Pan           int
	Duration      int
	Cut           bool
	CutTick       int
	SampleVolume  float64
	SourcePattern int
	SourceRow     int
}

// DetunePoint is one detuning automation value relative to the note start.
type DetunePoint struct {
	Tick  int
	Value float64
	Prog  int
}

// TempoPoint is a tempo/speed change at a tick.
type TempoPoint struct {
	Tick    int
	BPM     int
	Speed   int
	BPMLmms float64
}

// AutomationPoint is one value of a track automation curve.
type AutomationPoint struct {
	Tick  int
	Value float64
	Prog  int
}

// TrackAutomation carries volume and pan curves for a channel/sample/offset/filter/mutation combination.
type TrackAutomation struct {
	Channel  int
	Sample   int
	Offset   int
	Filtered bool
	Mutation int
	Amp      []AutomationPoint
	Pan      []AutomationPoint
}
