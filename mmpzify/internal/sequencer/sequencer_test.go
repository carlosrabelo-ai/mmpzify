package sequencer

import (
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func TestBuildPlanModel(t *testing.T) {
	empty, diagnostics := Build(nil, Options{})
	if empty == nil || len(diagnostics) != 0 {
		t.Fatalf("Build(nil) = %v, %v; want empty plan and no diagnostics", empty, diagnostics)
	}

	project := &tracker.Project{Format: tracker.FormatMOD, Channels: 4, SongLength: 1}
	plan, diagnostics := Build(project, Options{})
	if plan == nil {
		t.Fatal("Build(project) = nil, want plan")
	}
	if plan.Project != project {
		t.Fatal("plan.Project != project")
	}
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %v, want none", diagnostics)
	}
	if plan.TotalTicks != 0 || len(plan.Channels) != 0 {
		t.Fatalf("plan = %+v, want zero plan model", plan)
	}
}

func TestInitialChannelState(t *testing.T) {
	state := newChannelState(3)
	if state.index != 3 {
		t.Fatalf("index = %d, want 3", state.index)
	}
	if state.volume != 64 {
		t.Fatalf("volume = %d, want 64", state.volume)
	}
	if state.pan != 0 || state.noteActive || state.detuneOffset != 0 {
		t.Fatalf("state = %+v, want zero defaults", state)
	}
	if state.effectMemory == nil || len(state.effectMemory) != 0 {
		t.Fatalf("effectMemory = %v, want empty map", state.effectMemory)
	}
}
