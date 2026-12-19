package sequencer

import (
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func TestTremoloDepthScaling(t *testing.T) {
	cases := []struct {
		depth int
		want  int
	}{
		{depth: 1, want: 1},
		{depth: 8, want: 15},
		{depth: 16, want: 31},
	}
	for _, c := range cases {
		if got := tremoloDelta(16, c.depth); got != c.want {
			t.Fatalf("tremoloDelta(16,%d) = %d, want %d", c.depth, got, c.want)
		}
	}
}

func TestClamp(t *testing.T) {
	if got := tremoloVolume(60, 10); got != 64 {
		t.Fatalf("tremoloVolume(60,10) = %d, want 64", got)
	}
	if got := tremoloVolume(2, -10); got != 0 {
		t.Fatalf("tremoloVolume(2,-10) = %d, want 0", got)
	}
}

func TestMemory(t *testing.T) {
	state := channelState{effectMemory: map[string]int{}}
	if got := effectParam(&state, 0x7, 0x48); got != 0x48 {
		t.Fatalf("first 7xy = %#x, want 0x48", got)
	}
	if got := effectParam(&state, 0x7, 0); got != 0x48 {
		t.Fatalf("recalled 7xy = %#x, want 0x48", got)
	}
	state.volume = 32
	first := tremoloTick(&state, 4, 8, 1)
	second := tremoloTick(&state, 0, 0, 2)
	if first == 32 || second == 32 {
		t.Fatalf("tremolo values = %d,%d, want movement", first, second)
	}
}

func TestTremoloPosPersists(t *testing.T) {
	state := channelState{volume: 32}
	if got := tremoloTick(&state, 4, 8, 1); got != 38 {
		t.Fatalf("first tremolo volume = %d, want 38", got)
	}
	if state.tremoloPos != 4 {
		t.Fatalf("position = %d, want 4", state.tremoloPos)
	}
	if got := tremoloTick(&state, 4, 8, 1); got != 43 {
		t.Fatalf("second tremolo volume = %d, want 43", got)
	}
	if state.tremoloPos != 8 {
		t.Fatalf("persisted position = %d, want 8", state.tremoloPos)
	}
	if state.volume != 32 {
		t.Fatalf("base volume = %d, want unchanged 32", state.volume)
	}
	if got := tremoloTick(&state, 4, 8, 0); got != 32 || state.tremoloPos != 8 {
		t.Fatalf("tick 0 = %d pos %d, want 32 unchanged position 8", got, state.tremoloPos)
	}
}

func TestTremoloEventPoints(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Effect: 0xC, Param: 0x20}
	project.Patterns[0].Cells[1] = tracker.Cell{Note: 428, Instrument: 1, Effect: 0x7, Param: 0x48}
	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	if len(plan.Automation) != 1 || len(plan.Automation[0].Amp) != 6 {
		t.Fatalf("automation = %+v, want 6 tremolo amp points", plan.Automation)
	}
	amp := plan.Automation[0].Amp
	for i := 0; i < 6; i++ {
		if amp[i].Tick != 12+i*2 || amp[i].Prog != 1 {
			t.Fatalf("amp[%d] = %+v, want tick %d prog 1", i, amp[i], 12+i*2)
		}
	}
	if amp[0].Value != ampValue(32) || amp[1].Value == ampValue(32) {
		t.Fatalf("first tremolo points = %+v, want base 50 then movement", amp)
	}
}
