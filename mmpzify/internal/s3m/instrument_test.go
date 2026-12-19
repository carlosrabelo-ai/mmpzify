package s3m

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
)

func convertedUnsigned(raw []byte) []byte {
	out := append([]byte(nil), raw...)
	for i := range out {
		out[i] ^= 0x80
	}
	return out
}

func TestInstrumentParapointers(t *testing.T) {
	data := readFixture(t)
	project, diagnostics, err := ParseBytes(data, "fixture.s3m", Options{})
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("ParseBytes() error = %v diagnostics = %+v", err, diagnostics)
	}
	if len(project.Samples) != 2 {
		t.Fatalf("len(Samples) = %d, want 2", len(project.Samples))
	}
	if project.Samples[0].Index != 0 || project.Samples[0].Length != 0 || project.Samples[0].PCM != nil {
		t.Fatalf("sample 0 = %+v, want zero value", project.Samples[0])
	}

	sample := project.Samples[1]
	if sample.Index != 1 || sample.Name != "bass" || sample.Length != 512 {
		t.Fatalf("sample header = %+v", sample)
	}
	if sample.BitDepth != 8 || sample.Channels != 1 || sample.Rate != 8287 || sample.Volume != 64 {
		t.Fatalf("sample format = %+v", sample)
	}
	if !sample.LoopEnabled || sample.LoopStart != 64 || sample.LoopLength != 128 {
		t.Fatalf("sample loop = enabled:%v start:%d length:%d, want true/64/128", sample.LoopEnabled, sample.LoopStart, sample.LoopLength)
	}
	if len(sample.PCM) != 512 || sample.SHA256 != hashPCM(sample.PCM) {
		t.Fatalf("PCM len=%d sha=%q, want len 512 and matching sha", len(sample.PCM), sample.SHA256)
	}

	t.Run("absent pointer and fallback name", func(t *testing.T) {
		absent := cloneFixture(t)
		absent[0x62], absent[0x63] = 0, 0
		p, d, err := ParseBytes(absent, "absent.s3m", Options{})
		if err != nil || len(d) != 0 {
			t.Fatalf("ParseBytes() error = %v diagnostics = %+v", err, d)
		}
		if p.Samples[1].Length != 0 || p.Samples[1].PCM != nil || p.Samples[1].SHA256 != hashPCM(nil) {
			t.Fatalf("empty sample = %+v", p.Samples[1])
		}

		fallback := cloneFixture(t)
		for i := range fallback[0x70+instrumentTitleAt : 0x70+instrumentTitleAt+instrumentTitleLen] {
			fallback[0x70+instrumentTitleAt+i] = 0
		}
		p, d, err = ParseBytes(fallback, "fallback.s3m", Options{})
		if err != nil || len(d) != 0 {
			t.Fatalf("fallback ParseBytes() error = %v diagnostics = %+v", err, d)
		}
		if p.Samples[1].Name != "sample.raw" {
			t.Fatalf("fallback name = %q, want sample.raw", p.Samples[1].Name)
		}
	})

	t.Run("volume clamp", func(t *testing.T) {
		data := cloneFixture(t)
		data[0x70+instrumentVolumeAt] = 99
		project, diagnostics, err := ParseBytes(data, "volume.s3m", Options{})
		if err != nil {
			t.Fatalf("ParseBytes() error = %v", err)
		}
		if project.Samples[1].Volume != 64 {
			t.Fatalf("volume = %d, want 64", project.Samples[1].Volume)
		}
		d := findDiagnostic(diagnostics, "W_VOLUME_CLAMPED")
		if d == nil || d.Severity != diag.Warning {
			t.Fatalf("diagnostics = %+v, want W_VOLUME_CLAMPED", diagnostics)
		}
	})
}

func TestSamplePCMUnsigned(t *testing.T) {
	data := readFixture(t)
	project, diagnostics, err := ParseBytes(data, "fixture.s3m", Options{})
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("ParseBytes() error = %v diagnostics = %+v", err, diagnostics)
	}
	want := convertedUnsigned(data[0x200 : 0x200+512])
	if !bytes.Equal(project.Samples[1].PCM, want) {
		t.Fatalf("unsigned PCM mismatch: first bytes = %v, want %v", project.Samples[1].PCM[:8], want[:8])
	}
	sum := sha256.Sum256(want)
	if project.Samples[1].SHA256 != hex.EncodeToString(sum[:]) {
		t.Fatalf("SHA256 = %q, want %q", project.Samples[1].SHA256, hex.EncodeToString(sum[:]))
	}
}

func TestSamplePCMSigned(t *testing.T) {
	data := cloneFixture(t)
	binary.LittleEndian.PutUint16(data[0x2A:0x2C], 1)
	project, diagnostics, err := ParseBytes(data, "signed.s3m", Options{})
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("ParseBytes() error = %v diagnostics = %+v", err, diagnostics)
	}
	want := data[0x200 : 0x200+512]
	if !bytes.Equal(project.Samples[1].PCM, want) {
		t.Fatalf("signed PCM mismatch: first bytes = %v, want %v", project.Samples[1].PCM[:8], want[:8])
	}
	if project.Samples[1].SHA256 != hashPCM(want) {
		t.Fatalf("SHA256 = %q, want %q", project.Samples[1].SHA256, hashPCM(want))
	}
}

func TestSampleLoopClamp(t *testing.T) {
	t.Run("loop start past length disables", func(t *testing.T) {
		data := cloneFixture(t)
		binary.LittleEndian.PutUint32(data[0x70+instrumentLoopStartAt:0x70+instrumentLoopStartAt+4], 600)
		binary.LittleEndian.PutUint32(data[0x70+instrumentLoopEndAt:0x70+instrumentLoopEndAt+4], 700)
		project, diagnostics, err := ParseBytes(data, "loop.s3m", Options{})
		if err != nil {
			t.Fatalf("ParseBytes() error = %v", err)
		}
		s := project.Samples[1]
		if s.LoopEnabled || s.LoopStart != 0 || s.LoopLength != 0 {
			t.Fatalf("loop = enabled:%v start:%d length:%d, want disabled/0/0", s.LoopEnabled, s.LoopStart, s.LoopLength)
		}
		if findDiagnostic(diagnostics, "W_LOOP_CLAMPED") == nil {
			t.Fatalf("diagnostics = %+v, want W_LOOP_CLAMPED", diagnostics)
		}
	})

	t.Run("loop end clamps to length", func(t *testing.T) {
		data := cloneFixture(t)
		binary.LittleEndian.PutUint32(data[0x70+instrumentLoopStartAt:0x70+instrumentLoopStartAt+4], 64)
		binary.LittleEndian.PutUint32(data[0x70+instrumentLoopEndAt:0x70+instrumentLoopEndAt+4], 600)
		project, diagnostics, err := ParseBytes(data, "loop.s3m", Options{})
		if err != nil {
			t.Fatalf("ParseBytes() error = %v", err)
		}
		s := project.Samples[1]
		if !s.LoopEnabled || s.LoopStart != 64 || s.LoopLength != 448 {
			t.Fatalf("loop = enabled:%v start:%d length:%d, want true/64/448", s.LoopEnabled, s.LoopStart, s.LoopLength)
		}
		if findDiagnostic(diagnostics, "W_LOOP_CLAMPED") == nil {
			t.Fatalf("diagnostics = %+v, want W_LOOP_CLAMPED", diagnostics)
		}
	})

	t.Run("flag off and end <= start disable silently", func(t *testing.T) {
		off := cloneFixture(t)
		off[0x70+instrumentFlagsAt] = 0
		p, d, err := ParseBytes(off, "loop.s3m", Options{})
		if err != nil || len(d) != 0 {
			t.Fatalf("flag-off ParseBytes() error = %v diagnostics = %+v", err, d)
		}
		if p.Samples[1].LoopEnabled || p.Samples[1].LoopLength != 0 {
			t.Fatalf("flag-off loop = %+v, want disabled", p.Samples[1])
		}
		inverted := cloneFixture(t)
		binary.LittleEndian.PutUint32(inverted[0x70+instrumentLoopStartAt:0x70+instrumentLoopStartAt+4], 100)
		binary.LittleEndian.PutUint32(inverted[0x70+instrumentLoopEndAt:0x70+instrumentLoopEndAt+4], 100)
		p, d, err = ParseBytes(inverted, "loop.s3m", Options{})
		if err != nil || len(d) != 0 {
			t.Fatalf("inverted ParseBytes() error = %v diagnostics = %+v", err, d)
		}
		if p.Samples[1].LoopEnabled || p.Samples[1].LoopLength != 0 {
			t.Fatalf("inverted loop = %+v, want disabled", p.Samples[1])
		}
	})
}

func TestSampleTruncated(t *testing.T) {
	full := readFixture(t)
	truncated := full[:800]
	project, diagnostics, err := ParseBytes(truncated, "truncated.s3m", Options{})
	if err != nil {
		t.Fatalf("ParseBytes() error = %v", err)
	}
	s := project.Samples[1]
	if len(s.PCM) != 512 || s.Length != 512 {
		t.Fatalf("PCM len=%d Length=%d, want 512/512", len(s.PCM), s.Length)
	}
	for i := 0; i < 288; i++ {
		if s.PCM[i] != full[0x200+i]^0x80 {
			t.Fatalf("PCM[%d] = %d, want %d", i, s.PCM[i], full[0x200+i]^0x80)
		}
	}
	for i := 288; i < 512; i++ {
		if s.PCM[i] != 0x80 {
			t.Fatalf("padded PCM[%d] = %d, want 128", i, s.PCM[i])
		}
	}
	d := findDiagnostic(diagnostics, "W_SAMPLE_TRUNCATED")
	if d == nil || d.Severity != diag.Warning || d.Context.ByteOffset != 800 {
		t.Fatalf("diagnostics = %+v, want W_SAMPLE_TRUNCATED at 800", diagnostics)
	}

	strictProject, strictDiagnostics, strictErr := ParseBytes(truncated, "truncated.s3m", Options{Strict: true})
	if strictErr == nil || strictProject != nil {
		t.Fatalf("strict project=%v err=%v, want nil project and error", strictProject, strictErr)
	}
	e := findDiagnostic(strictDiagnostics, "E_TRUNCATED_SAMPLES")
	if e == nil || e.Severity != diag.Error {
		t.Fatalf("strict diagnostics = %+v, want E_TRUNCATED_SAMPLES error", strictDiagnostics)
	}
}

func TestUnsupportedSampleAndInstrument(t *testing.T) {
	tests := []struct {
		name   string
		modify func([]byte)
		code   string
	}{
		{
			name: "packed sample",
			modify: func(b []byte) {
				b[0x70+instrumentPackAt] = 1
			},
			code: "E_UNSUPPORTED_S3M_SAMPLE",
		},
		{
			name: "stereo sample",
			modify: func(b []byte) {
				b[0x70+instrumentFlagsAt] |= 0x02
			},
			code: "E_UNSUPPORTED_S3M_SAMPLE",
		},
		{
			name: "16-bit sample",
			modify: func(b []byte) {
				b[0x70+instrumentFlagsAt] |= 0x04
			},
			code: "E_UNSUPPORTED_S3M_SAMPLE",
		},
		{
			name: "invalid instrument type",
			modify: func(b []byte) {
				b[0x70] = 8
			},
			code: "E_BAD_S3M_HEADER",
		},
		{
			name: "instrument pointer out of bounds",
			modify: func(b []byte) {
				binary.LittleEndian.PutUint16(b[0x62:0x64], 1000)
			},
			code: "E_TRUNCATED_S3M",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := cloneFixture(t)
			tt.modify(data)
			project, diagnostics, err := ParseBytes(data, "bad.s3m", Options{})
			if err == nil || project != nil {
				t.Fatalf("ParseBytes() project=%v err=%v, want nil/error", project, err)
			}
			d := findDiagnostic(diagnostics, tt.code)
			if d == nil || d.Severity != diag.Error {
				t.Fatalf("diagnostics = %+v, want error %s", diagnostics, tt.code)
			}
		})
	}

	t.Run("opl instrument warning", func(t *testing.T) {
		data := cloneFixture(t)
		data[0x70] = 2
		project, diagnostics, err := ParseBytes(data, "opl.s3m", Options{})
		if err != nil {
			t.Fatalf("ParseBytes() error = %v", err)
		}
		s := project.Samples[1]
		if s.Length != 0 || s.PCM != nil || s.SHA256 != hashPCM(nil) {
			t.Fatalf("opl sample = %+v, want empty sample", s)
		}
		d := findDiagnostic(diagnostics, "W_UNSUPPORTED_S3M_INSTRUMENT")
		if d == nil || d.Severity != diag.Warning {
			t.Fatalf("diagnostics = %+v, want W_UNSUPPORTED_S3M_INSTRUMENT", diagnostics)
		}

		p, d2, err := ParseBytes(data, "opl.s3m", Options{Strict: true})
		if err == nil || p != nil {
			t.Fatalf("strict project=%v err=%v, want nil/error", p, err)
		}
		if len(d2) == 0 || d2[0].Severity != diag.Error {
			t.Fatalf("strict diagnostics = %+v, want promoted error", d2)
		}
	})
}
