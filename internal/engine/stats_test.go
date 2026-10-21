package engine

import "testing"

func TestStatsCountInputsAndSuccessfulHolds(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, AllowHardDrop: true, DisplayHold: true})
	e.Tick([]Input{{Type: "keydown", Key: "hold"}})
	e.Tick([]Input{{Type: "keydown", Key: "hold"}})

	st := e.Stats()
	if st.Inputs != 2 {
		t.Fatalf("inputs %d, want 2: both hold presses count", st.Inputs)
	}
	if st.Holds != 1 {
		t.Fatalf("holds %d, want 1: the second hold is holdlocked and never reaches Hold()", st.Holds)
	}
}

func TestHoldOptionDisablesHolding(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, AllowHardDrop: true, DisplayHold: false})
	e.Tick([]Input{{Type: "keydown", Key: "hold"}})
	if e.hasHeld {
		t.Fatal("a room without hold display must ignore the hold key")
	}
	if got := e.Stats().Holds; got != 0 {
		t.Fatalf("holds %d, want 0: the client returns before holding when display_hold is false", got)
	}
}

func TestSafelockedHardDropDoesNotCountAnInput(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, AllowHardDrop: true})
	e.falling.safeLock = 3
	e.Tick([]Input{{Type: "keydown", Key: "hardDrop"}})

	if got := e.Stats().Inputs; got != 0 {
		t.Fatalf("inputs %d, want 0: the client returns before counting a safelocked hard drop", got)
	}
}
