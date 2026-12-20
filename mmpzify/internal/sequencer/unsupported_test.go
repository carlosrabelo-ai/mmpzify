package sequencer

import "testing"

func unsupportedProject() *channelState {
	return &channelState{
		period:       428,
		noteActive:   true,
		effectMemory: map[string]int{},
	}
}

func TestE0xNoLongerWarns(t *testing.T) {
	state := unsupportedProject()
	_, diagnostics := dispatchPitch(state, 0xE, 0x00, 6, 0, 0, 0, 0)
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %+v, want none for E0x", diagnostics)
	}
	if !state.filterEnabled {
		t.Fatal("filterEnabled = false, want true after E00")
	}
}

func TestE3xNoLongerWarns(t *testing.T) {
	state := unsupportedProject()
	_, diagnostics := dispatchPitch(state, 0xE, 0x31, 6, 0, 0, 0, 0)
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %+v, want none for E3x", diagnostics)
	}
	if !state.glissando {
		t.Fatal("glissando = false, want true after E31")
	}
}

func TestWaveformNoLongerWarns(t *testing.T) {
	for _, param := range []int{0x41, 0x42, 0x43, 0x71, 0x72, 0x73} {
		state := unsupportedProject()
		if _, diagnostics := dispatchPitch(state, 0xE, param, 6, 0, 0, 0, 0); len(diagnostics) != 0 {
			t.Fatalf("param %#x diagnostics = %+v, want none", param, diagnostics)
		}
	}
}

func TestE4xOtherWaveformNoWarning(t *testing.T) {
	for _, param := range []int{0x40, 0x44, 0x48, 0x4F} {
		state := unsupportedProject()
		if _, diagnostics := dispatchPitch(state, 0xE, param, 6, 0, 0, 0, 0); len(diagnostics) != 0 {
			t.Fatalf("param %#x diagnostics = %+v, want none", param, diagnostics)
		}
		if state.vibratoWaveform != 0 {
			t.Fatalf("param %#x waveform = %d, want sine 0", param, state.vibratoWaveform)
		}
	}
}

func TestEFxWarning(t *testing.T) {
	state := unsupportedProject()
	_, diagnostics := dispatchPitch(state, 0xE, 0xF0, 6, 0, 0, 0, 0)
	if len(diagnostics) != 1 || diagnostics[0].Code != "W_EFFECT_UNSUPPORTED" {
		t.Fatalf("diagnostics = %+v, want W_EFFECT_UNSUPPORTED", diagnostics)
	}
}

func TestUnsupportedWarningEvenWhenInactive(t *testing.T) {
	state := &channelState{effectMemory: map[string]int{}}
	_, diagnostics := dispatchPitch(state, 0xE, 0xF0, 6, 0, 0, 0, 0)
	if len(diagnostics) != 1 || diagnostics[0].Code != "W_EFFECT_UNSUPPORTED" {
		t.Fatalf("diagnostics = %+v, want warning even without active note", diagnostics)
	}
}
