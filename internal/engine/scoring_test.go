package engine

import "testing"

func TestScoreForExtraLineClears(t *testing.T) {
	cases := []struct {
		lines int
		spin  SpinType
		want  float64
	}{
		{5, SpinNone, scorePenta},
		{6, SpinNone, scorePenta + 400},
		{7, SpinNone, scorePenta + 800},
		{6, SpinNormal, scoreTSpinPenta + 600},
		{7, SpinNormal, scoreTSpinPenta + 1200},
	}
	for _, c := range cases {
		if got := clearScore(c.lines, c.spin); got != c.want {
			t.Errorf("clearScore(%d, %q) = %v, want %v", c.lines, c.spin, got, c.want)
		}
	}
}

func hardDropScoreAt(y float64) int {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, AllowHardDrop: true})
	e.falling = newPiece(MinoO, e.board.width, e.board.height, e.kick)
	e.falling.y = y
	e.Tick([]Input{{Type: "keydown", Key: "hardDrop"}})
	return e.Stats().Score
}

func TestHardDropScoresEveryRowDropped(t *testing.T) {
	high := hardDropScoreAt(12.5)
	low := hardDropScoreAt(11.5)
	if high == 0 {
		t.Fatal("a hard drop on a tall stack must score something")
	}
	if diff := high - low; diff != int(scoreHardDrop) {
		t.Fatalf("one extra row scored %v, want %v: the client adds HARDDROP per row fallen", diff, scoreHardDrop)
	}
	if high%int(scoreHardDrop) != 0 {
		t.Fatalf("score %v is not a whole number of rows", high)
	}
}

func fullRow(e *Engine, row int, hole int) {
	for x := 0; x < e.board.width; x++ {
		if x == hole {
			continue
		}
		e.board.state[row][x] = &tile{mino: MinoGarbage}
	}
}

func quadLock(e *Engine) {
	for _, row := range []int{0, 1, 2, 3} {
		fullRow(e, row, 3)
	}
	e.falling = newPiece(MinoI, e.board.width, e.board.height, e.kick)
	e.falling.rotation = 1
	e.falling.x = 1
	e.falling.y = 3.5
	e.lock(false)
	if lines := e.Stats().Lines; lines%4 != 0 {
		panic("quadLock did not clear four lines")
	}
}

func TestComboPowerKeepsTheStrongestComboClear(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, AllowHardDrop: true})
	for i := 0; i < 3; i++ {
		quadLock(e)
	}

	st := e.Stats()
	if st.Combo != 3 {
		t.Fatalf("combo %d, want 3", st.Combo)
	}
	if st.ComboPower != 7 {
		t.Fatalf("combopower %d, want 7: the b2b chain raises the third quad's attack past the cap", st.ComboPower)
	}
	if st.TopCombo != 3 {
		t.Fatalf("topcombo %d, want 3", st.TopCombo)
	}
}

func TestComboTableNoneStopsTheComboCounter(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, AllowHardDrop: true, ComboTable: "none"})
	for i := 0; i < 2; i++ {
		quadLock(e)
	}

	st := e.Stats()
	if st.Combo != 0 || st.TopCombo != 0 {
		t.Fatalf("combo %d topcombo %d, want 0/0: a room without a combo table never counts a combo", st.Combo, st.TopCombo)
	}
}

func TestComboPowerCapsAtSeven(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, AllowHardDrop: true, GarbageSpecialBonus: false})
	e.stats.ComboPower = 7
	for i := 0; i < 3; i++ {
		quadLock(e)
	}
	if got := e.Stats().ComboPower; got != 7 {
		t.Fatalf("combopower %d, want 7: the client stops the counter at seven", got)
	}
}

func singleLock(e *Engine) {
	fullRow(e, 0, 3)
	e.falling = newPiece(MinoO, e.board.width, e.board.height, e.kick)
	e.falling.x = 2
	e.falling.y = 0.5
	e.lock(false)
}

func TestBtbPowerClearsWhenTheChainBreaks(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, AllowHardDrop: true, B2BChaining: true})
	quadLock(e)
	quadLock(e)
	if got := e.Stats().BtbPower; got == 0 {
		t.Fatalf("btbpower 0 while the chain is running")
	}
	singleLock(e)
	st := e.Stats()
	if st.B2B > 1 {
		t.Fatalf("b2b %d, want the chain broken", st.B2B)
	}
	if st.BtbPower != 0 {
		t.Fatalf("btbpower %d, want 0: the client clears the power when a clear breaks the chain", st.BtbPower)
	}
}
