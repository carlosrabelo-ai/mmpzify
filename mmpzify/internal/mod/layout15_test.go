package mod

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func modFixture(t *testing.T, name string) []byte {
	t.Helper()
	path := filepath.Join("..", "..", "..", "testdata", "mod", name)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%s) error = %v", path, err)
	}
	return data
}

func parse15Fixture(t *testing.T, opts Options) (*tracker.Project, []diag.Diagnostic, error) {
	t.Helper()
	return ParseBytes(modFixture(t, "fifteen_sample.mod"), "fifteen_sample.mod", opts)
}

func TestDetect15Sample(t *testing.T) {
	project, diagnostics, err := parse15Fixture(t, Options{})
	if err != nil {
		t.Fatalf("ParseBytes() error = %v; diagnostics = %v", err, diagnostics)
	}
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %v, want none", diagnostics)
	}
	if project.Format != tracker.FormatMOD {
		t.Fatalf("format = %q, want %q", project.Format, tracker.FormatMOD)
	}
	if project.Channels != fifteenChannels {
		t.Fatalf("channels = %d, want %d", project.Channels, fifteenChannels)
	}
	if project.Metadata["layout"] != "15-sample" || project.Metadata["magic"] != "" {
		t.Fatalf("metadata = %v, want layout 15-sample and empty magic", project.Metadata)
	}
	if len(project.Samples) != sixteenSamplesLen() {
		t.Fatalf("samples length = %d, want 16", len(project.Samples))
	}
}

func sixteenSamplesLen() int { return fifteenSampleCount + 1 }

func Test15SampleHeaderOffsets(t *testing.T) {
	project, _, err := parse15Fixture(t, Options{})
	if err != nil {
		t.Fatalf("ParseBytes() error = %v", err)
	}
	if project.Title != "Fifteen Sample" {
		t.Fatalf("title = %q, want Fifteen Sample", project.Title)
	}
	if project.SongLength != 2 {
		t.Fatalf("song length = %d, want 2", project.SongLength)
	}
	if project.Restart != 0 {
		t.Fatalf("restart = %d, want 0", project.Restart)
	}
	if len(project.Orders) != 2 || project.Orders[0] != 0 || project.Orders[1] != 1 {
		t.Fatalf("orders = %v, want [0 1]", project.Orders)
	}
	if len(project.Patterns) != 2 {
		t.Fatalf("patterns = %d, want 2", len(project.Patterns))
	}
}

func Test15SampleSampleHeaders(t *testing.T) {
	project, diagnostics, err := parse15Fixture(t, Options{})
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("ParseBytes() error = %v diagnostics = %v", err, diagnostics)
	}
	first := project.Samples[1]
	if first.Index != 1 || first.Name != "lead" || first.Length != 16 || first.Volume != 64 ||
		first.Finetune != 0 || first.LoopStart != 0 || first.LoopLength != 16 || !first.LoopEnabled ||
		first.BitDepth != 8 || first.Channels != 1 || first.Rate != 8287 {
		t.Fatalf("sample 1 = %+v, want lead length 16 volume 64 loop 0+16 enabled", first)
	}
	if len(first.PCM) != 16 || first.PCM[0] != 0 || first.PCM[15] != 15 {
		t.Fatalf("sample 1 PCM = %v, want bytes 0..15", first.PCM)
	}
	last := project.Samples[15]
	if last.Index != 15 || last.Name != "last" || last.Length != 4 || last.Volume != 48 ||
		last.Finetune != 1 || last.LoopEnabled || len(last.PCM) != 4 {
		t.Fatalf("sample 15 = %+v, want last length 4 volume 48 finetune 1 loop disabled", last)
	}
	for i := 2; i <= 14; i++ {
		if project.Samples[i].Length != 0 || len(project.Samples[i].PCM) != 0 {
			t.Fatalf("sample %d = %+v, want empty", i, project.Samples[i])
		}
	}
}

func Test15SamplePatternCount(t *testing.T) {
	project, _, err := parse15Fixture(t, Options{})
	if err != nil {
		t.Fatalf("ParseBytes() error = %v", err)
	}
	if len(project.Patterns) != 2 {
		t.Fatalf("patterns = %d, want 2", len(project.Patterns))
	}
	orders := make([]byte, 128)
	orders[0] = 0
	orders[1] = 2
	count, diagnostics, err := computePatternCountAtOffsets(
		orders, 2, 4, fifteenPatternDataOffset+3*1024, fifteenPatternDataOffset, fifteenOrderTableOffset,
	)
	if err != nil || len(diagnostics) != 0 || count != 3 {
		t.Fatalf("computePatternCountAtOffsets() = %d/%v/%v, want 3/no diagnostics", count, diagnostics, err)
	}
}

func Test15SamplePatternsAndPCM(t *testing.T) {
	project, _, err := parse15Fixture(t, Options{})
	if err != nil {
		t.Fatalf("ParseBytes() error = %v", err)
	}
	p0 := project.Patterns[0]
	if p0.Rows != 64 || len(p0.Cells) != 64*4 {
		t.Fatalf("pattern0 shape = rows %d cells %d, want 64/256", p0.Rows, len(p0.Cells))
	}
	if p0.Cells[0] != (tracker.Cell{Note: 428, Instrument: 1}) {
		t.Fatalf("pattern0 row0 ch0 = %+v, want note 428 instrument 1", p0.Cells[0])
	}
	if p0.Cells[1] != (tracker.Cell{Note: 856, Instrument: 1}) {
		t.Fatalf("pattern0 row0 ch1 = %+v, want note 856 instrument 1", p0.Cells[1])
	}
	if project.Patterns[1].Cells[0] != (tracker.Cell{Note: 428, Instrument: 15}) {
		t.Fatalf("pattern1 row0 ch0 = %+v, want note 428 instrument 15", project.Patterns[1].Cells[0])
	}
	first := project.Samples[1]
	sum := sha256.Sum256(first.PCM)
	if first.SHA256 != hex.EncodeToString(sum[:]) {
		t.Fatalf("sample 1 sha = %q, want %q", first.SHA256, hex.EncodeToString(sum[:]))
	}
	emptySum := sha256.Sum256(nil)
	if project.Samples[2].SHA256 != hex.EncodeToString(emptySum[:]) {
		t.Fatalf("empty sample sha = %q, want %q", project.Samples[2].SHA256, hex.EncodeToString(emptySum[:]))
	}
	if got := project.Samples[15].PCM; len(got) != 4 || got[0] != 4 || got[3] != 16 {
		t.Fatalf("sample 15 PCM = %v, want [4 8 12 16]", got)
	}
}

func Test15SampleTruncatedAndUnused(t *testing.T) {
	base := modFixture(t, "fifteen_sample.mod")
	truncated := append([]byte(nil), base[:len(base)-2]...)
	project, diagnostics, err := ParseBytes(truncated, "truncated.mod", Options{})
	if err != nil {
		t.Fatalf("ParseBytes(truncated) error = %v", err)
	}
	if !hasDiagnostic(diagnostics, "W_SAMPLE_TRUNCATED") {
		t.Fatalf("diagnostics = %v, want W_SAMPLE_TRUNCATED", diagnostics)
	}
	if len(project.Samples[15].PCM) != 4 || project.Samples[15].PCM[3] != 0 {
		t.Fatalf("truncated sample PCM = %v, want 4 bytes zero-padded", project.Samples[15].PCM)
	}

	unused := append(append([]byte(nil), base...), 0xAA, 0xBB)
	_, diagnostics, err = ParseBytes(unused, "unused.mod", Options{})
	if err != nil {
		t.Fatalf("ParseBytes(unused) error = %v", err)
	}
	if !hasDiagnostic(diagnostics, "W_UNUSED_BYTES") {
		t.Fatalf("diagnostics = %v, want W_UNUSED_BYTES", diagnostics)
	}
}

func Test15SampleBadSampleIndex(t *testing.T) {
	data := modFixture(t, "fifteen_sample.mod")
	copy(data[fifteenPatternDataOffset:fifteenPatternDataOffset+4], []byte{0x11, 0xAC, 0x00, 0x00})
	project, diagnostics, err := ParseBytes(data, "badidx.mod", Options{})
	if err != nil {
		t.Fatalf("ParseBytes() error = %v", err)
	}
	if !hasDiagnostic(diagnostics, "W_BAD_SAMPLE_INDEX") {
		t.Fatalf("diagnostics = %v, want W_BAD_SAMPLE_INDEX", diagnostics)
	}
	cell := project.Patterns[0].Cells[0]
	if cell.Instrument != 0 || cell.Note != 428 {
		t.Fatalf("cell = %+v, want instrument 0 note 428", cell)
	}
	found := false
	for _, diagnostic := range diagnostics {
		if diagnostic.Code == "W_BAD_SAMPLE_INDEX" && diagnostic.Context.ByteOffset == fifteenPatternDataOffset && diagnostic.Context.Sample == 16 {
			found = true
		}
	}
	if !found {
		t.Fatalf("diagnostics = %v, want W_BAD_SAMPLE_INDEX offset 600 sample 16", diagnostics)
	}
}

func Test15SampleUnreachablePatternDiagnosticsSuppressed(t *testing.T) {
	data := modFixture(t, "fifteen_sample.mod")
	data[fifteenSongLengthOffset] = 1
	copy(data[fifteenPatternDataOffset+1024:fifteenPatternDataOffset+1028], []byte{0x11, 0xAC, 0x00, 0x00})
	project, diagnostics, err := ParseBytes(data, "unreachable15.mod", Options{})
	if err != nil {
		t.Fatalf("ParseBytes() error = %v", err)
	}
	if hasDiagnostic(diagnostics, "W_BAD_SAMPLE_INDEX") {
		t.Fatalf("diagnostics = %v, want no W_BAD_SAMPLE_INDEX for unreachable pattern 1", diagnostics)
	}
	if len(project.Patterns) != 2 {
		t.Fatalf("patterns = %d, want 2", len(project.Patterns))
	}
	cell := project.Patterns[1].Cells[0]
	if cell.Note != 0x1AC || cell.Instrument != 0 {
		t.Fatalf("unreachable pattern cell = %+v, want note 0x1AC instrument 0", cell)
	}
}

func Test15SampleStrictPromotion(t *testing.T) {
	data := append(append([]byte(nil), modFixture(t, "fifteen_sample.mod")...), 0xAA)
	_, diagnostics, err := ParseBytes(data, "strict.mod", Options{Strict: true})
	if err == nil {
		t.Fatal("ParseBytes(strict) error = nil, want promoted warning")
	}
	if !hasDiagnostic(diagnostics, "W_UNUSED_BYTES") {
		t.Fatalf("diagnostics = %v, want W_UNUSED_BYTES", diagnostics)
	}
	for _, diagnostic := range diagnostics {
		if diagnostic.Code == "W_UNUSED_BYTES" && diagnostic.Severity != diag.Error {
			t.Fatalf("severity = %v, want Error", diagnostic.Severity)
		}
	}
}

func Test15SampleMalformedHeaders(t *testing.T) {
	data := modFixture(t, "fifteen_sample.mod")
	data[0x14+0x19] = 100
	binary.BigEndian.PutUint16(data[0x14+0x1A:], 100)
	project, diagnostics, err := ParseBytes(data, "malformed.mod", Options{})
	if err != nil {
		t.Fatalf("ParseBytes() error = %v", err)
	}
	if !hasDiagnostic(diagnostics, "W_VOLUME_CLAMPED") || !hasDiagnostic(diagnostics, "W_LOOP_CLAMPED") {
		t.Fatalf("diagnostics = %v, want W_VOLUME_CLAMPED and W_LOOP_CLAMPED", diagnostics)
	}
	if project.Samples[1].Volume != 64 {
		t.Fatalf("sample 1 volume = %d, want clamped 64", project.Samples[1].Volume)
	}
	if project.Samples[1].LoopEnabled {
		t.Fatalf("sample 1 loop = %+v, want disabled after clamp", project.Samples[1])
	}
	for _, diagnostic := range diagnostics {
		if diagnostic.Code == "W_VOLUME_CLAMPED" &&
			(diagnostic.Context.Sample != 1 || diagnostic.Context.ByteOffset != 0x14+0x19) {
			t.Fatalf("W_VOLUME_CLAMPED context = %+v, want sample 1 offset %d", diagnostic.Context, 0x14+0x19)
		}
		if diagnostic.Code == "W_LOOP_CLAMPED" &&
			(diagnostic.Context.Sample != 1 || diagnostic.Context.ByteOffset != 0x14+0x1A) {
			t.Fatalf("W_LOOP_CLAMPED context = %+v, want sample 1 offset %d", diagnostic.Context, 0x14+0x1A)
		}
	}

	badSong := modFixture(t, "fifteen_sample.mod")
	badSong[fifteenSongLengthOffset] = 0
	_, diagnostics, err = ParseBytes(badSong, "badsong.mod", Options{})
	if err == nil || !hasDiagnostic(diagnostics, "E_UNSUPPORTED_LAYOUT") {
		t.Fatalf("invalid-song-length candidate diagnostics=%v err=%v, want E_UNSUPPORTED_LAYOUT fallback", diagnostics, err)
	}
}

func Test15SamplePatternCountFallback(t *testing.T) {
	data := modFixture(t, "fifteen_sample.mod")
	data[fifteenOrderTableOffset+100] = 2
	project, diagnostics, err := ParseBytes(data, "fallback.mod", Options{})
	if err != nil {
		t.Fatalf("ParseBytes() error = %v; diagnostics = %v", err, diagnostics)
	}
	if !hasDiagnostic(diagnostics, "W_PATTERN_COUNT_FALLBACK") {
		t.Fatalf("diagnostics = %v, want W_PATTERN_COUNT_FALLBACK", diagnostics)
	}
	if len(project.Patterns) != 2 {
		t.Fatalf("patterns = %d, want fallback played count 2", len(project.Patterns))
	}
	for _, diagnostic := range diagnostics {
		if diagnostic.Code == "W_PATTERN_COUNT_FALLBACK" && diagnostic.Context.ByteOffset != fifteenPatternDataOffset {
			t.Fatalf("fallback offset = %d, want %d", diagnostic.Context.ByteOffset, fifteenPatternDataOffset)
		}
	}

	orders := make([]byte, 128)
	orders[0] = 0
	orders[1] = 1
	orders[100] = 5
	_, diagnostics, err = computePatternCountAtOffsets(
		orders, 2, 4, fifteenPatternDataOffset+1024, fifteenPatternDataOffset, fifteenOrderTableOffset,
	)
	if err == nil || !hasDiagnostic(diagnostics, "E_TRUNCATED_PATTERNS") {
		t.Fatalf("truncated patterns diagnostics=%v err=%v, want E_TRUNCATED_PATTERNS", diagnostics, err)
	}
	for _, diagnostic := range diagnostics {
		if diagnostic.Code == "E_TRUNCATED_PATTERNS" && diagnostic.Context.ByteOffset != fifteenPatternDataOffset {
			t.Fatalf("truncated offset = %d, want %d", diagnostic.Context.ByteOffset, fifteenPatternDataOffset)
		}
	}
	badOrders := make([]byte, 128)
	for i := range badOrders {
		badOrders[i] = 0xFF
	}
	_, diagnostics, err = computePatternCountAtOffsets(
		badOrders, 2, 4, fifteenPatternDataOffset+1024, fifteenPatternDataOffset, fifteenOrderTableOffset,
	)
	if err == nil || !hasDiagnostic(diagnostics, "E_BAD_ORDER") {
		t.Fatalf("bad order diagnostics=%v err=%v, want E_BAD_ORDER", diagnostics, err)
	}
	for _, diagnostic := range diagnostics {
		if diagnostic.Code == "E_BAD_ORDER" && diagnostic.Context.ByteOffset != fifteenOrderTableOffset {
			t.Fatalf("bad order offset = %d, want %d", diagnostic.Context.ByteOffset, fifteenOrderTableOffset)
		}
	}
}

func Test15SampleAssumeChannels(t *testing.T) {
	project, diagnostics, err := parse15Fixture(t, Options{AssumeChannels: 4})
	if err != nil || len(diagnostics) != 0 || project.Channels != 4 || project.Metadata["layout"] != "15-sample" {
		t.Fatalf("ParseBytes(assume 4) = %+v diagnostics=%v err=%v", project, diagnostics, err)
	}
	_, diagnostics, err = parse15Fixture(t, Options{AssumeChannels: 33})
	if err == nil || !hasDiagnostic(diagnostics, "E_BAD_CHANNELS") {
		t.Fatalf("ParseBytes(assume 33) diagnostics=%v err=%v, want E_BAD_CHANNELS", diagnostics, err)
	}
}

func Test15SampleDetectionDoesNotBreak31Sample(t *testing.T) {
	data := modFixture(t, "one_sample.mod")
	project, diagnostics, err := ParseBytes(data, "one_sample.mod", Options{})
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("ParseBytes(31) error = %v diagnostics = %v", err, diagnostics)
	}
	if project.Channels != 4 || project.Metadata["magic"] != "M.K." || len(project.Samples) != 32 {
		t.Fatalf("31-sample project = channels %d magic %q samples %d", project.Channels, project.Metadata["magic"], len(project.Samples))
	}
	if _, ok := project.Metadata["layout"]; ok {
		t.Fatalf("31-sample metadata unexpectedly has layout: %v", project.Metadata)
	}

	badMagic := append([]byte(nil), data...)
	copy(badMagic[magicOffset:magicOffset+4], "ZZZZ")
	_, diagnostics, err = ParseBytes(badMagic, "badmagic.mod", Options{})
	if err == nil || !hasDiagnostic(diagnostics, "E_BAD_MAGIC") {
		t.Fatalf("bad magic diagnostics=%v err=%v, want E_BAD_MAGIC", diagnostics, err)
	}
}
