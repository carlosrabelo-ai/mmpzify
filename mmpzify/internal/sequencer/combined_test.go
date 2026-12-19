package sequencer

import "testing"

func Test5xyRouting(t *testing.T) {
	state := channelState{
		period:       500,
		targetPeriod: 428,
		volume:       64,
		effectMemory: map[string]int{},
	}
	if got := combinedPitch(&state, 0x5, 0x14, 0); got != 500 {
		t.Fatalf("tick 0 period = %d, want 500", got)
	}
	if got := combinedPitch(&state, 0x5, 0x14, 1); got != 480 {
		t.Fatalf("tick 1 period = %d, want 480", got)
	}
	if got := combinedPitch(&state, 0x5, 0, 1); got != 460 {
		t.Fatalf("recalled period = %d, want 460", got)
	}
	if state.volume != 64 {
		t.Fatalf("volume = %d, want 64", state.volume)
	}
	if state.effectMemory["3xx"] != 0x14 {
		t.Fatalf("3xx memory = %#x, want 0x14", state.effectMemory["3xx"])
	}
}

func Test6xyRouting(t *testing.T) {
	state := channelState{
		period:       428,
		volume:       64,
		effectMemory: map[string]int{},
	}
	if got := combinedPitch(&state, 0x6, 0x48, 0); got != 428 {
		t.Fatalf("tick 0 period = %d, want 428", got)
	}
	if got := combinedPitch(&state, 0x6, 0x48, 1); got != 452 {
		t.Fatalf("tick 1 period = %d, want 452", got)
	}
	if got := combinedPitch(&state, 0x6, 0, 2); got != 473 {
		t.Fatalf("recalled period = %d, want 473", got)
	}
	if state.volume != 64 {
		t.Fatalf("volume = %d, want 64", state.volume)
	}
	if state.effectMemory["4xy"] != 0x48 {
		t.Fatalf("4xy memory = %#x, want 0x48", state.effectMemory["4xy"])
	}
}

func TestCombinedDispatchUsesSharedMemory(t *testing.T) {
	state := channelState{
		period:       428,
		noteActive:   true,
		effectMemory: map[string]int{},
	}
	first, diagnostics := dispatchPitch(&state, 0x5, 0x30, 6, 856, 0, 0, 0)
	if len(diagnostics) != 0 || len(first) != 6 {
		t.Fatalf("5xy dispatch = %+v diagnostics %v, want 6 points", first, diagnostics)
	}
	if state.effectMemory["3xx"] != 0x30 || state.targetPeriod != 856 {
		t.Fatalf("5xy memory/target = %#x/%d, want 0x30/856", state.effectMemory["3xx"], state.targetPeriod)
	}
	recalled, _ := dispatchPitch(&state, 0x5, 0, 6, 0, 0, 0, 0)
	if len(recalled) != 6 || recalled[len(recalled)-1].Period != 856 {
		t.Fatalf("recalled 5xy = %+v, want target period 856", recalled)
	}

	vibState := channelState{
		period:       428,
		noteActive:   true,
		effectMemory: map[string]int{},
	}
	vib, _ := dispatchPitch(&vibState, 0x6, 0x48, 6, 0, 0, 0, 0)
	if len(vib) != 6 || vibState.effectMemory["4xy"] != 0x48 {
		t.Fatalf("6xy dispatch = %+v memory %#x, want 6 points and 0x48", vib, vibState.effectMemory["4xy"])
	}
	vibRecall, _ := dispatchPitch(&vibState, 0x6, 0, 6, 0, 0, 0, 0)
	if len(vibRecall) != 6 {
		t.Fatalf("recalled 6xy = %+v, want 6 points", vibRecall)
	}
}
