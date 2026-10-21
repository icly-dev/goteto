package engine

import "testing"

func duoTestEngine() *Engine {
	return New(Config{Width: 10, Height: 20, Buffer: 20, KickSet: "SRS+", LockResets: 15, LockTime: 30, Zenith: true, ZenithDuo: true, ZenithMod: "duo", ReceiveMultiplier: 1, GarbageSeed: 987654321})
}

func TestDuoBlackoutBoardBurnsOneGarbageDrawPerFilledCell(t *testing.T) {
	e := duoTestEngine()
	top := e.board.fullHeight() - 1
	e.board.state[0][1] = &tile{mino: MinoT}
	e.board.state[7][4] = &tile{mino: MinoI}
	e.board.state[top][9] = &tile{mino: MinoL}
	cells := 0
	for y := range e.board.state {
		for x := range e.board.state[y] {
			if e.board.state[y][x] != nil {
				cells++
			}
		}
	}
	ref := newRNG(e.garbage.rng.value)
	for i := 0; i < cells; i++ {
		ref.nextFloat()
	}
	e.duoIncapacitateSelf()
	if !e.zenith.incapacitated || !e.paused {
		t.Fatalf("incapacitated=%v paused=%v, want both", e.zenith.incapacitated, e.paused)
	}
	if e.garbage.rng.value != ref.value {
		t.Fatalf("garbage rng %d after blackout, want %d (%d draws)", e.garbage.rng.value, ref.value, cells)
	}
	for y := range e.board.state {
		for x := range e.board.state[y] {
			if e.board.state[y][x] == nil {
				continue
			}
			if e.board.state[y][x].mino != MinoGarbage {
				t.Fatalf("cell %d,%d = %q, want garbage", x, y, e.board.state[y][x].mino)
			}
		}
	}
}

func TestDuoRevivePromptListUsesTheDeckQuota(t *testing.T) {
	e := duoTestEngine()
	e.zenith.floor = 7
	e.zenith.reviveLevel = 0
	list := e.revivePromptList()
	if len(list) != 3 {
		t.Fatalf("prompt count = %d, want 3", len(list))
	}
	ranks := map[string]int{}
	seen := map[string]bool{}
	for _, spec := range list {
		ranks[spec.Rank]++
		if seen[spec.ID] {
			t.Fatalf("duplicate prompt %q", spec.ID)
		}
		seen[spec.ID] = true
		for _, mod := range spec.Mods {
			if e.hasZenithMod(mod) {
				t.Fatalf("prompt %q needs active mod %q", spec.ID, mod)
			}
		}
	}
	if ranks["E"] != 2 || ranks["D"] != 1 {
		t.Fatalf("ranks = %v, want two E and one D", ranks)
	}
}

func TestDuoCompletedObjectiveUnlocksTheNextAsStunned(t *testing.T) {
	e := duoTestEngine()
	e.zenith.allyIncapacitated = true
	e.zenith.revivePrompts = []revivePrompt{
		{id: "rotate", target: 80},
		{id: "combo", target: 5, locked: true},
	}
	e.duoIncrement("rotate", 80)
	if !e.zenith.revivePrompts[0].complete {
		t.Fatal("rotate objective did not complete")
	}
	second := &e.zenith.revivePrompts[1]
	if second.locked || !second.stunned {
		t.Fatalf("second objective locked=%v stunned=%v, want unlocked and stunned", second.locked, second.stunned)
	}
	e.duoIncrement("combo", 1)
	if second.count != 0 {
		t.Fatalf("stunned objective counted %d, want 0", second.count)
	}
	e.duoClearPromptStuns()
	e.duoIncrement("combo", 1)
	if second.count != 1 {
		t.Fatalf("objective counted %d after the stun cleared, want 1", second.count)
	}
}

func TestDuoAllObjectivesCompleteRevivesAfterTwelveFrames(t *testing.T) {
	e := duoTestEngine()
	e.zenith.allyIncapacitated = true
	e.zenith.altitude = 908.5
	e.zenith.revivePrompts = []revivePrompt{{id: "rotate", target: 1}}
	e.frame = 1000
	e.duoIncrement("rotate", 1)
	if got := e.zenith.reviveOtherAt; got != 1012 {
		t.Fatalf("revive scheduled at %d, want 1012", got)
	}
	if e.zenith.highestRevive != 908.5 {
		t.Fatalf("highest revive = %v, want 908.5", e.zenith.highestRevive)
	}
}
