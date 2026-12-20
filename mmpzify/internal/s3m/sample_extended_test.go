package s3m

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
)

func extendedFixture(t *testing.T, sampleType, flags, channelBytes int, loopStart, loopEnd int) []byte {
	t.Helper()
	data := cloneFixture(t)
	binary.LittleEndian.PutUint16(data[0x2A:0x2C], uint16(sampleType))
	binary.LittleEndian.PutUint32(data[0x80:0x84], uint32(channelBytes))
	data[0x70+instrumentFlagsAt] = byte(flags)
	binary.LittleEndian.PutUint32(data[0x70+instrumentLoopStartAt:0x70+instrumentLoopStartAt+4], uint32(loopStart))
	binary.LittleEndian.PutUint32(data[0x70+instrumentLoopEndAt:0x70+instrumentLoopEndAt+4], uint32(loopEnd))
	return data
}

func TestSample16BitSigned(t *testing.T) {
	data := extendedFixture(t, 1, 0x04, 8, 0, 0)
	input := []int16{1000, -2000, 30000, -30000}
	for i, value := range input {
		binary.LittleEndian.PutUint16(data[0x200+i*2:], uint16(value))
	}
	project, diagnostics, err := ParseBytes(data, "s16.s3m", Options{})
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("ParseBytes() error = %v diagnostics = %+v", err, diagnostics)
	}
	sample := project.Samples[1]
	if sample.Length != 8 || sample.BitDepth != 16 || sample.Channels != 1 || sample.LoopEnabled {
		t.Fatalf("sample = %+v, want 16-bit mono length 8 no loop", sample)
	}
	want := data[0x200 : 0x200+8]
	if !bytes.Equal(sample.PCM, want) {
		t.Fatalf("PCM = %v, want %v", sample.PCM, want)
	}
	if sample.SHA256 != hashPCM(want) {
		t.Fatalf("SHA = %q, want %q", sample.SHA256, hashPCM(want))
	}
}

func TestSample16BitUnsigned(t *testing.T) {
	data := extendedFixture(t, 2, 0x04, 8, 0, 0)
	input := []uint16{0x0000, 0x8000, 0xFFFF, 0x7FFF}
	for i, value := range input {
		binary.LittleEndian.PutUint16(data[0x200+i*2:], value)
	}
	project, diagnostics, err := ParseBytes(data, "u16.s3m", Options{})
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("ParseBytes() error = %v diagnostics = %+v", err, diagnostics)
	}
	want := make([]byte, 8)
	for i, value := range input {
		binary.LittleEndian.PutUint16(want[i*2:], value^0x8000)
	}
	if !bytes.Equal(project.Samples[1].PCM, want) {
		t.Fatalf("PCM = %v, want %v", project.Samples[1].PCM, want)
	}
	if project.Samples[1].BitDepth != 16 || project.Samples[1].Channels != 1 {
		t.Fatalf("sample = %+v, want 16-bit mono", project.Samples[1])
	}
}

func TestSampleStereo8(t *testing.T) {
	data := extendedFixture(t, 2, 0x02, 4, 0, 0)
	copy(data[0x200:0x204], []byte{1, 2, 3, 4})
	copy(data[0x204:0x208], []byte{5, 6, 7, 8})
	project, diagnostics, err := ParseBytes(data, "stereo8.s3m", Options{})
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("ParseBytes() error = %v diagnostics = %+v", err, diagnostics)
	}
	sample := project.Samples[1]
	want := []byte{1 ^ 0x80, 5 ^ 0x80, 2 ^ 0x80, 6 ^ 0x80, 3 ^ 0x80, 7 ^ 0x80, 4 ^ 0x80, 8 ^ 0x80}
	if sample.Length != 8 || sample.BitDepth != 8 || sample.Channels != 2 {
		t.Fatalf("sample = %+v, want 8-bit stereo length 8", sample)
	}
	if !bytes.Equal(sample.PCM, want) {
		t.Fatalf("PCM = %v, want %v", sample.PCM, want)
	}
}

func TestSampleStereo16(t *testing.T) {
	data := extendedFixture(t, 1, 0x06, 8, 0, 0)
	left := []int16{1, 2, 3, 4}
	right := []int16{5, 6, 7, 8}
	for i, value := range left {
		binary.LittleEndian.PutUint16(data[0x200+i*2:], uint16(value))
	}
	for i, value := range right {
		binary.LittleEndian.PutUint16(data[0x208+i*2:], uint16(value))
	}
	project, diagnostics, err := ParseBytes(data, "stereo16.s3m", Options{})
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("ParseBytes() error = %v diagnostics = %+v", err, diagnostics)
	}
	sample := project.Samples[1]
	want := make([]byte, 16)
	for frame := 0; frame < 4; frame++ {
		binary.LittleEndian.PutUint16(want[(frame*2)*2:], uint16(left[frame]))
		binary.LittleEndian.PutUint16(want[(frame*2+1)*2:], uint16(right[frame]))
	}
	if sample.Length != 16 || sample.BitDepth != 16 || sample.Channels != 2 {
		t.Fatalf("sample = %+v, want 16-bit stereo length 16", sample)
	}
	if !bytes.Equal(sample.PCM, want) {
		t.Fatalf("PCM = %v, want %v", sample.PCM, want)
	}
}

func TestSampleLoopFramesExtended(t *testing.T) {
	data := extendedFixture(t, 1, 0x05, 16, 4, 12)
	for i := 0; i < 8; i++ {
		binary.LittleEndian.PutUint16(data[0x200+i*2:], uint16(i*100))
	}
	project, diagnostics, err := ParseBytes(data, "loop16.s3m", Options{})
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("ParseBytes() error = %v diagnostics = %+v", err, diagnostics)
	}
	sample := project.Samples[1]
	if !sample.LoopEnabled || sample.LoopStart != 2 || sample.LoopLength != 4 {
		t.Fatalf("loop = enabled:%v start:%d length:%d, want true/2/4 frames", sample.LoopEnabled, sample.LoopStart, sample.LoopLength)
	}
	if sample.Length != 16 || sample.BitDepth != 16 {
		t.Fatalf("sample = %+v, want 16 bytes 16-bit", sample)
	}
}

func TestSampleTruncatedExtended(t *testing.T) {
	data := extendedFixture(t, 1, 0x06, 8, 0, 0)
	for i := 0; i < 16; i++ {
		data[0x200+i] = byte(i + 1)
	}
	truncated := data[:0x20A]
	project, diagnostics, err := ParseBytes(truncated, "truncated.s3m", Options{})
	if err != nil {
		t.Fatalf("ParseBytes() error = %v", err)
	}
	sample := project.Samples[1]
	if sample.Length != 16 || sample.BitDepth != 16 || sample.Channels != 2 || len(sample.PCM) != 16 {
		t.Fatalf("sample = %+v, want 16-bit stereo 16 bytes", sample)
	}
	d := findDiagnostic(diagnostics, "W_SAMPLE_TRUNCATED")
	if d == nil || d.Severity != diag.Warning || d.Context.ByteOffset != 0x20A {
		t.Fatalf("diagnostics = %+v, want W_SAMPLE_TRUNCATED at 0x20A", diagnostics)
	}
	sp, sd, serr := ParseBytes(truncated, "truncated.s3m", Options{Strict: true})
	if serr == nil || sp != nil {
		t.Fatalf("strict project=%v err=%v, want nil/error", sp, serr)
	}
	if findDiagnostic(sd, "E_TRUNCATED_SAMPLES") == nil {
		t.Fatalf("strict diagnostics = %+v, want E_TRUNCATED_SAMPLES", sd)
	}
}

func TestSampleOddLength(t *testing.T) {
	data := extendedFixture(t, 1, 0x04, 5, 0, 0)
	copy(data[0x200:0x205], []byte{1, 0, 2, 0, 99})
	project, diagnostics, err := ParseBytes(data, "odd.s3m", Options{})
	if err != nil {
		t.Fatalf("ParseBytes() error = %v", err)
	}
	sample := project.Samples[1]
	if sample.Length != 4 || len(sample.PCM) != 4 || !bytes.Equal(sample.PCM, []byte{1, 0, 2, 0}) {
		t.Fatalf("sample = %+v, want two 16-bit frames ignoring trailing byte", sample)
	}
	d := findDiagnostic(diagnostics, "W_SAMPLE_TRUNCATED")
	if d == nil || d.Severity != diag.Warning {
		t.Fatalf("diagnostics = %+v, want W_SAMPLE_TRUNCATED for odd length", diagnostics)
	}
	sp, sd, serr := ParseBytes(data, "odd.s3m", Options{Strict: true})
	if serr == nil || sp != nil || findDiagnostic(sd, "E_TRUNCATED_SAMPLES") == nil {
		t.Fatalf("strict project=%v diagnostics=%+v err=%v, want E_TRUNCATED_SAMPLES", sp, sd, serr)
	}
}
