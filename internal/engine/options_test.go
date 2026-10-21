package engine

import (
	"slices"
	"testing"
)

func cancelQueue(amount int) *garbageQueue {
	q := newGarbageQueue(garbageConfig{seed: 1, speed: 0})
	q.queue = []incomingGarbage{{amount: amount, cid: 1, size: 1}}
	return q
}

func TestCancelMultiplierAddsCancelBonus(t *testing.T) {
	for _, tc := range []struct {
		name       string
		multiplier float64
		duo        bool
		amount     int
		want       int
	}{
		{name: "default", multiplier: 1, amount: 2, want: 2},
		{name: "double", multiplier: 2, amount: 2, want: 4},
		{name: "triple", multiplier: 3, amount: 2, want: 6},
		{name: "zeroduoblocks", multiplier: 0, amount: 2, want: 2},
		{name: "duodoubles", multiplier: 2, duo: true, amount: 2, want: 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := cancelQueue(32)
			if tc.multiplier != 1 {
				q.config.cancelMultiplier = tc.multiplier
			}
			q.config.zenithDuo = tc.duo
			_, cancelled := q.cancelUnits(0, tc.amount+q.cancelBonus(tc.amount, 0))
			got := 0
			for _, c := range cancelled {
				got += c.amount
			}
			if got != tc.want {
				t.Fatalf("cancelled %d rows with multiplier %v (duo %v), want %d", got, tc.multiplier, tc.duo, tc.want)
			}
		})
	}
}

func TestCancelMultiplierRoundsLikeTheRoom(t *testing.T) {
	for _, tc := range []struct {
		rounding string
		want     int
	}{
		{rounding: "down", want: 4},
		{rounding: "rng", want: 4},
	} {
		t.Run(tc.rounding, func(t *testing.T) {
			q := cancelQueue(32)
			q.config.cancelMultiplier = 1.5
			q.config.rounding = tc.rounding
			_, cancelled := q.cancelUnits(0, 3+q.cancelBonus(3, 0))
			got := 0
			for _, c := range cancelled {
				got += c.amount
			}
			if got < 3 || got > 6 {
				t.Fatalf("cancelled %d rows for 3 attack at 1.5x, want 4..6", got)
			}
		})
	}
}

func TestInfiniteHoldLetsEveryPieceBeHeld(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, DisplayHold: true, InfiniteHold: true})
	if !e.hold() {
		t.Fatal("first hold refused")
	}
	if !e.hold() {
		t.Fatal("second hold refused with infinite_hold")
	}
	if got := e.Stats().Holds; got != 2 {
		t.Fatalf("counted %d holds, want 2", got)
	}
}

func TestInfiniteHoldOffLocksAfterOneHold(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, DisplayHold: true, AllowHardDrop: true})
	if !e.hold() {
		t.Fatal("first hold refused")
	}
	if e.hold() {
		t.Fatal("second hold accepted without infinite_hold")
	}
	if got := e.Stats().Holds; got != 1 {
		t.Fatalf("counted %d holds, want 1", got)
	}
	e.Tick([]Input{{Type: "keydown", Key: "hardDrop"}})
	if e.Dead() {
		t.Fatal("engine died on the drop")
	}
	if !e.hold() {
		t.Fatal("hold refused on the next piece")
	}
}

func TestNoSZOkeepsTheFrontOutOfSZO(t *testing.T) {
	szo := map[Mino]bool{MinoS: true, MinoZ: true, MinoO: true}
	fronts := map[Mino]int{}
	rotated := 0
	for seed := int64(1); seed <= 40; seed++ {
		plain := newQueue(seed, "7-bag")
		avoiding := newQueue(seed, "7-bag")
		avoiding.noSZO = true
		avoiding.avoidSZO()
		first := plain.next()
		if szo[first] {
			rotated++
		}
		got := avoiding.next()
		if szo[got] {
			t.Fatalf("seed %d front %q under no_szo", seed, got)
		}
		fronts[got]++
		if first != got && !szo[first] {
			t.Fatalf("seed %d front %q changed although it was allowed", seed, first)
		}
	}
	if rotated == 0 {
		t.Fatal("no seed produced a s/z/o front, so the test proves nothing")
	}
}

func TestNoSZOrotatesInsideTheFirstBagOnly(t *testing.T) {
	szo := map[Mino]bool{MinoS: true, MinoZ: true, MinoO: true}
	for seed := int64(1); seed <= 5000; seed++ {
		plain := newQueue(seed, "7-bag")
		plain.repopulate()
		raw := append([]Mino(nil), plain.pieces...)
		shifts := 0
		for shifts < 7 && szo[raw[shifts]] {
			shifts++
		}
		if shifts == 0 {
			continue
		}
		q := newQueue(seed, "7-bag")
		q.noSZO = true
		q.avoidSZO()
		q.repopulate()
		want := append(append(append([]Mino{}, raw[shifts:7]...), raw[:shifts]...), raw[7:]...)
		if !slices.Equal(q.pieces, want) {
			t.Fatalf("seed %d: queue %v under no_szo, want %v", seed, q.pieces, want)
		}
		return
	}
	t.Fatal("no seed produced a s/z/o front")
}

func TestAllClearChargesLiftsB2BAfterAnAllClear(t *testing.T) {
	cfg := Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, AllClear: true, AllClearGarbage: 10, AllClearB2B: 0, B2BChargeAt: 4, AllClearCharges: true}
	e := New(cfg)
	inc, broke := e.updateB2B(1, SpinNone, true)
	if broke {
		t.Fatal("all clear broke the chain")
	}
	if inc != 5 {
		t.Fatalf("all clear added %d to b2b, want 5", inc)
	}
	if e.Stats().B2B != 5 {
		t.Fatalf("b2b is %d after an all clear, want 5", e.Stats().B2B)
	}
}

func TestAllClearChargesOffLeavesB2BAlone(t *testing.T) {
	cfg := Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, AllClear: true, AllClearB2B: 0, B2BChargeAt: 4}
	e := New(cfg)
	e.stats.B2B = 2
	inc, broke := e.updateB2B(1, SpinNone, true)
	if !broke || inc != 0 {
		t.Fatalf("all clear added %d (broke %v) without allclear_charges, want 0 and a break", inc, broke)
	}
	if e.Stats().B2B != 0 {
		t.Fatalf("b2b is %d without an increment, want 0", e.Stats().B2B)
	}
}

func firstGarbageRise(t *testing.T, phase int) int {
	t.Helper()
	e := New(Config{Seed: 1, Width: 10, Height: 40, Buffer: 20, HasGarbage: true,
		GarbageEntry: "instant", GarbageSpeed: 20, GarbagePhase: phase, GarbageBlocking: "combo blocking",
		Opponents: []int64{7}, AllowHardDrop: true})
	e.Tick([]Input{garbageInteraction(1, 1, 0, 0, 7)})
	key := "keydown"
	for f := 1; f < 200; f++ {
		e.Tick([]Input{{Type: key, Key: "hardDrop"}})
		if key == "keydown" {
			key = "keyup"
		} else {
			key = "keydown"
		}
		if e.Dead() {
			t.Fatalf("phase %d died before garbage rose", phase)
		}
		if e.board.garbageRows() > 0 {
			return e.Frame()
		}
	}
	t.Fatalf("phase %d never rose a row", phase)
	return 0
}

func TestGarbagePhaseDelaysTanking(t *testing.T) {
	plain := firstGarbageRise(t, 0)
	phased := firstGarbageRise(t, 6)
	if got, want := phased-plain, 32; got != want {
		t.Fatalf("garbagephase 6 rose %d frames after the unphased run, want %d: the hit waits garbagespeed and then two phase windows", got, want)
	}
}

func receivedWithoutKeys(t *testing.T, cap int) (received, cells int) {
	t.Helper()
	e := New(Config{Seed: 5, Width: 10, Height: 20, Buffer: 20, HasGarbage: true,
		GarbageEntry: "delayed", GarbageARE: 40, GarbageCap: 8, GarbageAbsoluteCap: cap,
		GarbageBlocking: "combo blocking", Opponents: []int64{7},
		Gravity: 0.02, LockTime: 30, LockResets: 15})
	seq := 0
	for f := 0; f < 2000; f++ {
		var in []Input
		if f%60 == 0 && seq < 10 {
			seq++
			in = append(in, garbageInteraction(1, 1, 0, 0, 7))
		}
		e.Tick(in)
	}
	for _, row := range e.board.state {
		for _, c := range row {
			if c != nil && (c.mino == MinoGarbage || c.mino == MinoBomb) {
				cells++
			}
		}
	}
	return e.Stats().GarbageReceive, cells
}

func TestReceivedCountsShieldedPackets(t *testing.T) {
	cases := []struct {
		cap, received, cells int
	}{
		{0, 10, 90},
		{1, 10, 9},
	}
	for _, c := range cases {
		received, cells := receivedWithoutKeys(t, c.cap)
		if received != c.received {
			t.Fatalf("garbageabsolutecap %d: received %d, want %d", c.cap, received, c.received)
		}
		if cells != c.cells {
			t.Fatalf("garbageabsolutecap %d: landed %d garbage cells, want %d", c.cap, cells, c.cells)
		}
	}
}
