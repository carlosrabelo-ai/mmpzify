package sequencer

import "testing"

func Test3xxMemory(t *testing.T) {
	state := channelState{effectMemory: map[string]int{}}
	if got := effectParam(&state, 0x3, 0x20); got != 0x20 {
		t.Fatalf("first 3xx = %#x, want 0x20", got)
	}
	if got := effectParam(&state, 0x3, 0); got != 0x20 {
		t.Fatalf("recalled 3xx = %#x, want 0x20", got)
	}
	if got := effectParam(&state, 0x5, 0); got != 0x20 {
		t.Fatalf("5xy should share 3xx memory, got %#x", got)
	}
	if got := effectParam(&state, 0x5, 0x30); got != 0x30 {
		t.Fatalf("updated 5xy = %#x, want 0x30", got)
	}
	if got := effectParam(&state, 0x3, 0); got != 0x30 {
		t.Fatalf("recalled 3xx after 5xy = %#x, want 0x30", got)
	}
}

func Test4xyMemory(t *testing.T) {
	state := channelState{effectMemory: map[string]int{}}
	if got := effectParam(&state, 0x4, 0x37); got != 0x37 {
		t.Fatalf("first 4xy = %#x, want 0x37", got)
	}
	if got := effectParam(&state, 0x4, 0); got != 0x37 {
		t.Fatalf("recalled 4xy = %#x, want 0x37", got)
	}
	if got := effectParam(&state, 0x6, 0); got != 0x37 {
		t.Fatalf("6xy should share 4xy memory, got %#x", got)
	}
	if got := effectParam(&state, 0x6, 0x48); got != 0x48 {
		t.Fatalf("updated 6xy = %#x, want 0x48", got)
	}
	if got := effectParam(&state, 0x4, 0); got != 0x48 {
		t.Fatalf("recalled 4xy after 6xy = %#x, want 0x48", got)
	}
}

func Test1xxHasNoMemory(t *testing.T) {
	state := channelState{effectMemory: map[string]int{}}
	if got := effectParam(&state, 0x1, 0x20); got != 0x20 {
		t.Fatalf("1xx = %#x, want 0x20", got)
	}
	if len(state.effectMemory) != 0 {
		t.Fatalf("memory = %v, want empty", state.effectMemory)
	}
	if got := effectParam(&state, 0x1, 0); got != 0 {
		t.Fatalf("1xx zero = %#x, want 0", got)
	}
	if got := effectParam(&state, 0x2, 0x40); got != 0x40 {
		t.Fatalf("2xx = %#x, want 0x40", got)
	}
	if len(state.effectMemory) != 0 {
		t.Fatalf("memory after 2xx = %v, want empty", state.effectMemory)
	}
}
