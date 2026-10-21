package engine

import (
	"encoding/json"
	"math"
	"os"
	"testing"
)

type zenithBagCase struct {
	Seed     int64    `json:"seed"`
	Volatile bool     `json:"volatile"`
	Streak   int      `json:"streak"`
	Pieces   []string `json:"pieces"`
}

func TestZenithBagMatchesClient(t *testing.T) {
	raw, err := os.ReadFile("testdata/zenithbag.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	var file struct {
		Cases []zenithBagCase `json:"cases"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatalf("parse fixture: %v", err)
	}
	if len(file.Cases) == 0 {
		t.Fatal("fixture has no cases")
	}
	for _, c := range file.Cases {
		e := New(Config{Seed: c.Seed, BagType: "zenith", ZenithVolatile: c.Volatile, Width: 10, Height: 20, Buffer: 20, KickSet: "SRS+", LockResets: 15, LockTime: 30})
		for i := 0; i < 5; i++ {
			e.queue.next()
		}
		e.cancelStreak = c.Streak
		for i, want := range c.Pieces {
			got := e.queue.next()
			if string(got) != want {
				t.Fatalf("seed %d volatile %v streak %d: piece %d = %q, want %q", c.Seed, c.Volatile, c.Streak, i, got, want)
			}
		}
	}
}

func TestCancelStreakFollowsLineClears(t *testing.T) {
	cases := []struct {
		name     string
		start    int
		lines    int
		symbol   Mino
		spin     SpinType
		allClear bool
		want     int
	}{
		{"quad", 10, 4, MinoT, SpinNone, false, 7},
		{"quad floors at zero", 2, 4, MinoT, SpinNone, false, 0},
		{"quad plus all clear", 10, 4, MinoT, SpinNone, true, 10},
		{"i piece spin clear", 10, 1, MinoI, SpinNormal, false, 8},
		{"t spin clear keeps the streak", 10, 2, MinoT, SpinNormal, false, 10},
		{"all clear alone", 10, 2, MinoT, SpinNone, true, 13},
	}
	for _, c := range cases {
		e := New(Config{Width: 10, Height: 20, Buffer: 20, KickSet: "SRS+", LockResets: 15, LockTime: 30})
		e.cancelStreak = c.start
		e.lastSpin = c.spin
		e.adjustCancelStreak(c.lines, piece{symbol: c.symbol}, c.allClear)
		if e.cancelStreak != c.want {
			t.Errorf("%s: streak = %d, want %d", c.name, e.cancelStreak, c.want)
		}
	}
}

func TestZenithLineRules(t *testing.T) {
	cases := []struct {
		name   string
		cfg    Config
		lines  int
		spin   SpinType
		expect int
	}{
		{"plain room keeps five", Config{}, 5, SpinNormal, 5},
		{"zenith clamps a penta", Config{Zenith: true}, 5, SpinNormal, 4},
		{"zenith keeps a quad", Config{Zenith: true}, 4, SpinNormal, 4},
		{"allspin_reversed flattens a plain clear", Config{Zenith: true, ZenithMod: "allspin_reversed"}, 3, SpinNone, 1},
		{"allspin_reversed keeps a spin", Config{Zenith: true, ZenithMod: "allspin_reversed"}, 2, SpinNormal, 2},
		{"allspin_reversed keeps a mini spin", Config{Zenith: true, ZenithMod: "allspin_reversed"}, 2, SpinMini, 2},
		{"allspin_reversed ignores a miss", Config{Zenith: true, ZenithMod: "allspin_reversed"}, 0, SpinNone, 0},
	}
	for _, c := range cases {
		if got := zenithLines(c.cfg, c.lines, c.spin); got != c.expect {
			t.Errorf("%s: lines %d, want %d", c.name, got, c.expect)
		}
	}
}

func TestZenithHoldsAttacksUntilTheDrain(t *testing.T) {
	e := New(Config{Buffer: 20, HasGarbage: true, Zenith: true, Opponents: []int64{7}, AllowHardDrop: true})
	if got := e.garbage.size(); got != 0 {
		t.Fatalf("no garbage before the attack: %d", got)
	}
	e.Tick([]Input{garbageInteraction(4, 1, 0, 0, 7)})
	if len(e.garbage.hesitated) != 0 {
		t.Fatalf("the drain step runs in the same frame, %d packets left behind", len(e.garbage.hesitated))
	}
	if got := e.garbage.size(); got != 4 {
		t.Fatalf("the drained packet enters the queue: got %d, want 4", got)
	}
	if want := int64(e.frame) + int64(e.cfg.GarbageSpeed); !e.garbage.queue[0].scheduled || e.garbage.queue[0].at != want {
		t.Fatalf("the packet starts its wait on the drain frame: got %d, want %d", e.garbage.queue[0].at, want)
	}
}

func TestIncomingAttackResetsTheStalePieceCounter(t *testing.T) {
	zenith := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, HasGarbage: true, Zenith: true, Opponents: []int64{7}})
	zenith.zenith.stalePieces = 40
	zenith.Tick([]Input{garbageInteraction(2, 1, 0, 0, 7)})
	if zenith.zenith.stalePieces != 0 {
		t.Fatalf("stale pieces after a pending attack = %d, want 0", zenith.zenith.stalePieces)
	}

	versus := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, HasGarbage: true, Opponents: []int64{7}})
	versus.zenith.stalePieces = 40
	versus.Tick([]Input{garbageInteraction(2, 1, 0, 0, 7)})
	if versus.zenith.stalePieces != 0 {
		t.Fatalf("stale pieces in a versus room = %d, want 0", versus.zenith.stalePieces)
	}

	volatile := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, HasGarbage: true, Zenith: true, ZenithVolatile: true, Opponents: []int64{7}})
	volatile.zenith.stalePieces = 40
	volatile.Tick([]Input{garbageInteraction(40, 1, 0, 0, 7)})
	if volatile.zenith.stalePieces != 40 {
		t.Fatalf("stale pieces after an exploded attack = %d, want 40: the parts reset it when they are delivered", volatile.zenith.stalePieces)
	}
}

func TestZenithMergesPacketsFromOneOpponent(t *testing.T) {
	g := newGarbageQueue(garbageConfig{boardWidth: 10, holeSize: 1, zenith: true, seed: 1})
	g.receive(0, incomingGarbage{amount: 2, size: 1, gameid: 7}, incomingGarbage{amount: 3, size: 1, gameid: 7})
	if len(g.hesitated) != 2 || len(g.queue) != 0 {
		t.Fatalf("zenith packets wait: hesitated %d queue %d", len(g.hesitated), len(g.queue))
	}
	g.drainHesitated(10)
	if len(g.queue) != 1 {
		t.Fatalf("packets from one opponent merge: queue holds %d", len(g.queue))
	}
	if g.queue[0].amount != 5 {
		t.Fatalf("merged amount %d, want 5", g.queue[0].amount)
	}
}

func TestZenithSplitsLargeAttacksIntoAnExplodeWave(t *testing.T) {
	g := newGarbageQueue(garbageConfig{boardWidth: 10, holeSize: 1, zenith: true, seed: 1})
	g.receive(0, incomingGarbage{amount: 10, size: 1, gameid: 7}, incomingGarbage{amount: 10, size: 1, gameid: 7})
	g.drainHesitated(100)
	if len(g.queue) != 0 {
		t.Fatalf("a merged attack of 20 must not enter the queue, got %d packets", len(g.queue))
	}
	if len(g.exploding) != 4 {
		t.Fatalf("explode wave parts %d, want 4", len(g.exploding))
	}
	for i, s := range g.exploding {
		if s.item.amount != 4 {
			t.Fatalf("part %d amount %d, want 4", i, s.item.amount)
		}
		if want := int64(100 + 60 + 30*i); s.at != want {
			t.Fatalf("part %d due %d, want %d", i, s.at, want)
		}
	}
	g.processExplode(160)
	if len(g.queue) != 1 || g.queue[0].amount != 4 {
		t.Fatalf("the first part enters the queue on its due frame, got %d", len(g.queue))
	}
}

func TestZenithReceivedCountsOnlyDeliveredExplodeParts(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, Zenith: true, ZenithVolatile: true, HasGarbage: true, Opponents: []int64{7}})
	packets := make([]Input, 0, 4)
	for i := 0; i < 4; i++ {
		packets = append(packets, garbageInteraction(10, 1, 0, 0, 7))
	}
	e.Tick(packets)
	if got := e.Stats().GarbageReceive; got != 0 {
		t.Fatalf("received %d at the explode, want 0: only the delivered parts count", got)
	}
	due := make(map[int64]int, 4)
	for _, s := range e.garbage.exploding {
		due[s.at] += s.item.amount
	}
	if len(due) != 4 {
		t.Fatalf("explode wave parts %d, want 4", len(due))
	}
	total := 0
	for _, amount := range due {
		total += amount
	}
	if total >= 40 {
		t.Fatalf("delivered %d of 40, want the capacity to drop the overflow", total)
	}
	for i := 0; i < 200; i++ {
		e.Tick(nil)
		frame := int64(e.frame)
		want := 0
		for at, amount := range due {
			if at <= frame {
				want += amount
			}
		}
		if got := e.Stats().GarbageReceive; got != want {
			t.Fatalf("frame %d: received %d, want %d: each part counts on its delivery frame", frame, got, want)
		}
	}
	if got := e.Stats().GarbageReceive; got != total {
		t.Fatalf("received %d, want %d: the overflow above the wave capacity is never counted", got, total)
	}
}

func TestVolatileReversedKeepsTheFirstColumn(t *testing.T) {
	g := newGarbageQueue(garbageConfig{boardWidth: 10, holeSize: 1, messiness: Messiness{Within: 1}, mod: "volatile_reversed", seed: 5})
	g.nextColumn()
	start := g.lastColumn
	g.queue = []incomingGarbage{{amount: 2, size: 1, active: true, status: garbageSpawn}}
	tanked := g.tank(0, 2, nil)
	if len(tanked) != 2 {
		t.Fatalf("tanked %d rows, want 2", len(tanked))
	}
	if tanked[0].column != start {
		t.Errorf("first row keeps the last column: got %d, want %d", tanked[0].column, start)
	}
	_ = tanked[1].column
}

func TestZenithKillAwardsABonus(t *testing.T) {
	e := New(Config{Buffer: 20, HasGarbage: true, Zenith: true, GameID: 3, AllowHardDrop: true})
	e.zenith.rank = 4
	e.ige(IGEData{Type: "kev", Data: IGEInner{Killer: 3}})
	if e.stats.Kills != 1 {
		t.Fatalf("kills %d, want 1", e.stats.Kills)
	}
	if got, want := e.zenith.bonusRemaining, 15.0; got != want {
		t.Fatalf("kill bonus %v, want %v", got, want)
	}
}

func TestZenithCancelAwardsClimb(t *testing.T) {
	e := New(Config{Buffer: 20, HasGarbage: true, Zenith: true, Opponents: []int64{7}, AllowHardDrop: true})
	e.zenith.rank = 3
	e.garbage.queue = []incomingGarbage{{amount: 5, size: 1, cid: 1}}
	before := e.zenith.climbPts
	e.fightLines([]int{3})
	if e.zenith.climbPts <= before {
		t.Fatalf("cancelling garbage awards climb: %v -> %v", before, e.zenith.climbPts)
	}
}

func TestZenithFavouredColumnPrefersTheLowestStack(t *testing.T) {
	g := newGarbageQueue(garbageConfig{boardWidth: 10, holeSize: 1, zenith: true, seed: 7})
	b := newBoard(10, 20, 20)
	for y := 0; y < 12; y++ {
		for x := 0; x < 10; x++ {
			if x == 6 {
				continue
			}
			b.state[y][x] = &tile{mino: MinoGarbage}
		}
	}
	b.state[12][0] = &tile{mino: MinoO}
	g.board = b
	g.favor = 33
	column := g.nextColumn()
	if column == 0 {
		t.Fatalf("the chooser must avoid the tallest column, got %d", column)
	}
}

func TestZenithClimbsDuringTheSpawnDelay(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, Zenith: true})
	e.falling = nil
	e.spawnDelay = 10
	before := e.zenith.altitude
	e.Tick(nil)
	if e.spawnDelay != 9 || e.frame != 1 {
		t.Fatalf("spawn delay = %d frame = %d, want 9 and 1", e.spawnDelay, e.frame)
	}
	if e.zenith.altitude <= before {
		t.Fatalf("altitude = %v after an ARE frame, want more than %v: the client updates the zenith every frame", e.zenith.altitude, before)
	}
}

func TestZenithIncomingGarbageGrowsWithHeightAndStreak(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, Zenith: true, ZenithVolatile: true, ReceiveMultiplier: 1})
	e.zenith.altitude = 1200
	amount, _ := e.zenithAmplifyIncoming(4, 100)
	if amount <= 4 {
		t.Fatalf("a packet from far below grew to %d, want more than 4", amount)
	}
	near, _ := e.zenithAmplifyIncoming(4, 1200)
	if near != 4 {
		t.Fatalf("a packet from the same height gave %d, want 4", near)
	}
	e.cancelStreak = 40
	_, phase := e.zenithAmplifyIncoming(4, 1200)
	e.zenith.altitude = 400
	e.garbage.phase = 160
	_, phase = e.zenithAmplifyIncoming(4, 400)
	if phase != 160 {
		t.Fatalf("volatile keeps the full phase, got %d", phase)
	}
	e.cfg.ZenithVolatile = false
	_, phase = e.zenithAmplifyIncoming(4, 400)
	if phase != 80 {
		t.Fatalf("a long cancel streak halves the phase, got %d want 80", phase)
	}
}

func TestZenithGraceTableComesFromTheOptions(t *testing.T) {
	e := New(Config{Buffer: 20, HasGarbage: true, Zenith: true, ZenithGrace: []float64{0, 0.1, 0.1, 0.1}})
	e.zenith.targetingGrace = 2
	e.zenith.lastAttackTime = 0
	for i := 0; i < 7; i++ {
		e.updateZenith()
		e.frame++
	}
	if e.zenith.targetingGrace != 1 {
		t.Fatalf("grace with the option table = %d, want 1", e.zenith.targetingGrace)
	}
}

func TestZenithGraceKeepsTheDefaultTableWithoutAnOption(t *testing.T) {
	e := New(Config{Buffer: 20, HasGarbage: true, Zenith: true})
	e.zenith.targetingGrace = 2
	e.zenith.lastAttackTime = 0
	for i := 0; i < 7; i++ {
		e.updateZenith()
		e.frame++
	}
	if e.zenith.targetingGrace != 2 {
		t.Fatalf("grace with the default table = %d, want 2", e.zenith.targetingGrace)
	}
}

func TestZenithZeroAwardStillRefreshesTheDecayClock(t *testing.T) {
	e := New(Config{Buffer: 20, HasGarbage: true, Zenith: true})
	e.frame = 40
	e.zenith.targetingGrace = 5
	e.zenith.lastAttackTime = 0
	e.zenithAwardHasBeenAttacked(0)
	if e.zenith.lastAttackTime != 40 {
		t.Fatalf("decay clock = %d, want 40", e.zenith.lastAttackTime)
	}
	if e.zenith.targetingGrace != 5 {
		t.Fatalf("grace = %d, want 5", e.zenith.targetingGrace)
	}
}

func TestZenithFavourReadsTheHoleOfTheLowestGarbageRow(t *testing.T) {
	e := New(Config{Buffer: 20, HasGarbage: true, Zenith: true, Width: 10, Height: 20})
	for x := 0; x < 10; x++ {
		if x == 6 {
			continue
		}
		e.board.state[0][x] = &tile{mino: MinoGarbage}
	}
	if hole := e.garbage.lastGarbageHole(); hole != 6 {
		t.Fatalf("hole = %d, want 6", hole)
	}
}

func TestZenithGraceAwardsTheDrainedPacket(t *testing.T) {
	e := New(Config{Buffer: 20, HasGarbage: true, Zenith: true, ZenithVolatile: true, Opponents: []int64{7}, AllowHardDrop: true})
	e.Tick([]Input{garbageInteraction(4, 1, 0, 0, 7)})
	if got, want := e.zenith.targetingGrace, 4; got != want {
		t.Fatalf("grace after a 4 unit attack = %d, want %d", got, want)
	}
}

func TestZenithExplodeWaveDoesNotAwardGrace(t *testing.T) {
	e := New(Config{Buffer: 20, HasGarbage: true, Zenith: true, ZenithVolatile: true, Opponents: []int64{7}, AllowHardDrop: true})
	e.Tick([]Input{garbageInteraction(20, 1, 0, 0, 7)})
	if got := e.zenith.targetingGrace; got != 0 {
		t.Fatalf("an attack that explodes must not award grace, got %d", got)
	}
	if len(e.garbage.exploding) == 0 {
		t.Fatal("a 20 unit attack must explode")
	}
}

func TestZenithGraceScalesTheChangeEndReroll(t *testing.T) {
	for seed := int64(1); seed < 20000; seed++ {
		g := newGarbageQueue(garbageConfig{seed: seed, boardWidth: 10, holeSize: 1, zenith: true, messiness: Messiness{Change: 0.675, Within: 0.27}})
		g.grace = 9
		g.hasLastColumn = true
		g.lastColumn = 4
		g.queue = []incomingGarbage{{amount: 1, size: 1, active: true, status: garbageSpawn}}
		within := g.rng.nextFloat()
		changeEnd := g.rng.nextFloat()
		if within <= 0.135 || changeEnd <= 0.3375 || changeEnd >= 0.675 {
			continue
		}
		g.rng = newRNG(seed)
		g.tank(0, 1, nil)
		if g.lastColumn != 4 {
			t.Fatalf("seed %d: grace 9 scales the change threshold to 0.3375, column moved to %d", seed, g.lastColumn)
		}
		if g.hasChangedColumn {
			t.Fatalf("seed %d: grace 9 scales the change threshold to 0.3375, the row rerolled", seed)
		}
		return
	}
	t.Fatal("no seed produced the random draws this case needs")
}

func TestZenithKeepsLastColumnWhenTheFirstBatchHasNone(t *testing.T) {
	g := newGarbageQueue(garbageConfig{seed: 3, boardWidth: 10, holeSize: 1, zenith: true, messiness: Messiness{Within: 1}})
	if g.hasLastColumn {
		t.Fatal("a fresh queue starts without a last column")
	}
	g.queue = []incomingGarbage{{amount: 1, size: 1, active: true, status: garbageSpawn}}
	before := g.rng.value
	g.tank(0, 1, nil)
	if !g.hasLastColumn {
		t.Fatal("the first tank must pick a column")
	}
	ref := newRNG(before)
	draws := 0
	for draws < 32 && ref.value != g.rng.value {
		ref.nextFloat()
		draws++
	}
	if draws != 2 {
		t.Fatalf("the first batch spends no within draw: %d draws, want 2", draws)
	}
}

func TestZenithPacketWaitsTwoGarbagePhaseWindows(t *testing.T) {
	g := newGarbageQueue(garbageConfig{seed: 1, boardWidth: 10, holeSize: 1, speed: 20, phase: 54, zenith: true})
	g.push(incomingGarbage{amount: 1, size: 1}, 0)
	g.pump(20)
	g.pump(74)
	if rows := g.tank(127, 1, nil); len(rows) != 0 {
		t.Fatalf("a packet with delay 54 spawns at 20+2*54, not 127: %d rows", len(rows))
	}
	g.pump(128)
	if rows := g.tank(128, 1, nil); len(rows) != 1 {
		t.Fatalf("the packet must tank at 128, got %d rows", len(rows))
	}
}

func TestZenithPacketKeepsThePhaseItArrivedWith(t *testing.T) {
	e := New(Config{Buffer: 20, HasGarbage: true, Zenith: true, Opponents: []int64{7}, AllowHardDrop: true})
	e.garbage.phase = 48
	e.Tick([]Input{garbageInteraction(4, 1, 0, 0, 7)})
	if len(e.garbage.queue) != 1 {
		t.Fatalf("queue holds %d packets, want 1", len(e.garbage.queue))
	}
	if got, want := e.garbage.queue[0].phase, 48; got != want {
		t.Fatalf("the packet keeps the phase it arrived with: got %d, want %d", got, want)
	}
}

func TestZenithExpertCancelAwardsTheFlatClimb(t *testing.T) {
	e := New(Config{Buffer: 20, HasGarbage: true, Zenith: true, ZenithExpert: true, Opponents: []int64{7}, AllowHardDrop: true})
	e.garbage.queue = []incomingGarbage{{amount: 5, size: 1, cid: 1}}
	before := e.zenith.climbPts
	beforeBonus := e.zenith.bonusRemaining
	e.fightLines([]int{3})
	if got, want := e.zenith.climbPts-before, 0.05; got < want-1e-9 || got > want+1e-9 {
		t.Fatalf("an expert cancel awards a flat 0.05 climb, got %v", got)
	}
	if e.zenith.bonusRemaining != beforeBonus {
		t.Fatalf("an expert cancel awards no altitude bonus, bonus moved %v -> %v", beforeBonus, e.zenith.bonusRemaining)
	}
}

func TestZenithSingleLineAddsOneAtTheFirstCombo(t *testing.T) {
	zenith := Config{Zenith: true, ZenithMod: "volatile"}
	if got := damageCalc(1, SpinNone, MinoI, 0, 0, 1, 0, true, zenith); got != 1 {
		t.Errorf("zenith first-combo single = %v, want 1", got)
	}
	if got := damageCalc(1, SpinNone, MinoI, 0, 0, 2, 0, true, zenith); got != 0 {
		t.Errorf("zenith later-combo single = %v, want 0", got)
	}
	if got := damageCalc(1, SpinNone, MinoI, 0, 0, 1, 0, true, Config{Zenith: true, ZenithExpert: true}); got != 0 {
		t.Errorf("zenith expert single = %v, want 0", got)
	}
	if got := damageCalc(1, SpinNone, MinoI, 0, 0, 1, 0, true, Config{Zenith: true, ZenithMod: "messy_reversed"}); got != 0 {
		t.Errorf("reversed single = %v, want 0", got)
	}
	if got := damageCalc(1, SpinNone, MinoI, 0, 0, 1, 0, true, Config{}); got != 0 {
		t.Errorf("plain single = %v, want 0", got)
	}
	if got := damageCalc(1, SpinNormal, MinoT, 0, 0, 1, 0, true, zenith); got != dmgTSpinSingle {
		t.Errorf("zenith tspin single = %v, want %d", got, dmgTSpinSingle)
	}
}

func TestZenithSicknessBucketsOverflowTheCancelStreak(t *testing.T) {
	e := New(Config{Width: 10, Height: 20, Buffer: 20, KickSet: "SRS+", LockResets: 15, LockTime: 30})
	e.lastSpin = SpinNormal
	e.cancelStreak = 20
	for _, column := range []int{3, 5, 6} {
		e.adjustCancelStreak(1, piece{symbol: MinoJ, x: column}, false)
	}
	if e.cancelStreak != 18 {
		t.Fatalf("lj bucket streak = %d, want 18", e.cancelStreak)
	}
	e.cancelStreak = 20
	for _, column := range []int{3, 4, 5} {
		e.adjustCancelStreak(4, piece{symbol: MinoT, x: column}, false)
	}
	if e.cancelStreak != 7 {
		t.Fatalf("quad bucket streak = %d, want 7", e.cancelStreak)
	}
	e.cancelStreak = 20
	for _, column := range []int{3, 5, 6} {
		e.adjustCancelStreak(1, piece{symbol: MinoS, x: column}, false)
	}
	if e.cancelStreak != 18 {
		t.Fatalf("sz bucket streak = %d, want 18", e.cancelStreak)
	}
}

func TestZenithStalePiecesAwardAtSeventyFive(t *testing.T) {
	e := New(Config{Width: 10, Height: 20, Buffer: 20, KickSet: "SRS+", LockResets: 15, LockTime: 30})
	e.zenith.stalePieces = 74
	e.noteLockedPiece()
	if e.cancelStreak != 5 || e.zenith.stalePieces != 75 {
		t.Fatalf("streak = %d pieces = %d, want 5 and 75", e.cancelStreak, e.zenith.stalePieces)
	}
	e.noteLockedPiece()
	if e.cancelStreak != 5 {
		t.Fatalf("streak = %d after 76 pieces, want 5", e.cancelStreak)
	}
}

func TestZenithStaleTimeAwardsEveryHalfHour(t *testing.T) {
	e := New(Config{Width: 10, Height: 20, Buffer: 20, KickSet: "SRS+", LockResets: 15, LockTime: 30, Zenith: true})
	e.zenith.staleTime = -1800
	e.frame = 0
	e.updateZenith()
	if e.cancelStreak != 5 {
		t.Fatalf("streak = %d, want 5", e.cancelStreak)
	}
}

func TestZenithFlatILineCountsTheColumnBesideTheWall(t *testing.T) {
	newEngine := func() *Engine {
		e := New(Config{Seed: 1, BagType: "zenith", Width: 10, Height: 20, Buffer: 20, KickSet: "SRS+", LockResets: 15, LockTime: 30})
		e.cancelStreak = 0
		return e
	}
	fallingI := func(x int) *piece {
		return &piece{symbol: MinoI, shape: shapeOf(MinoI), x: x, y: 13, rotation: 1}
	}

	e := newEngine()
	e.board.add(MinoI, [][2]int{{9, 10}, {9, 11}, {9, 12}, {9, 13}})
	if got := e.flatILineBonus(*fallingI(6)); got != 3 {
		t.Fatalf("flat I beside the wall = %d, want 3", got)
	}

	e = newEngine()
	e.board.add(MinoI, [][2]int{{5, 10}, {5, 11}, {5, 12}, {5, 13}})
	if got := e.flatILineBonus(*fallingI(3)); got != 0 {
		t.Fatalf("flat I mid-board = %d, want 0", got)
	}

	e = newEngine()
	e.board.add(MinoI, [][2]int{{9, 10}, {9, 11}, {9, 12}})
	if got := e.flatILineBonus(*fallingI(6)); got != 0 {
		t.Fatalf("flat I beside three tiles = %d, want 0", got)
	}

	e = newEngine()
	e.board.add(MinoI, [][2]int{{9, 10}, {9, 11}, {9, 12}, {9, 13}})
	flat := fallingI(6)
	flat.rotation = 0
	if got := e.flatILineBonus(*flat); got != 0 {
		t.Fatalf("horizontal I = %d, want 0", got)
	}
}

func TestZenithReversedModsSeedTheQueue(t *testing.T) {
	e := New(Config{Seed: 7, BagType: "zenith", Zenith: true, ZenithMod: "allspin_reversed", Width: 10, Height: 20, Buffer: 20, KickSet: "SRS+", LockResets: 15, LockTime: 30, GarbageSpeed: 20})
	if got := len(e.garbage.queue); got != 10 {
		t.Fatalf("allspin_reversed queued %d rows, want 10", got)
	}
	seen := make(map[int]bool)
	for _, item := range e.garbage.queue {
		if !item.hasColumn || item.phase != 0 || item.amount != 1 || !item.active || item.status != garbageSpawn {
			t.Fatalf("seeded row = %+v, want one row with a fixed column and delay 0", item)
		}
		if item.column < 0 || item.column >= 10 || seen[item.column] {
			t.Fatalf("seeded column %d is out of range or repeated", item.column)
		}
		seen[item.column] = true
	}

	inv := New(Config{Seed: 7, BagType: "zenith", Zenith: true, ZenithMod: "invisible_reversed", Width: 10, Height: 20, Buffer: 20, KickSet: "SRS+", LockResets: 15, LockTime: 30, GarbageSpeed: 20})
	if got := len(inv.garbage.queue); got != 3 {
		t.Fatalf("invisible_reversed queued %d rows, want 3", got)
	}

	plain := New(Config{Seed: 7, BagType: "zenith", Zenith: true, ZenithMod: "volatile", Width: 10, Height: 20, Buffer: 20, KickSet: "SRS+", LockResets: 15, LockTime: 30, GarbageSpeed: 20})
	if got := len(plain.garbage.queue); got != 0 {
		t.Fatalf("unseeded mod queued %d rows, want 0", got)
	}
}

func TestZenithSeededColumnSkipsTheChooser(t *testing.T) {
	e := New(Config{Seed: 3, BagType: "zenith", Zenith: true, ZenithMod: "allspin_reversed", Width: 10, Height: 20, Buffer: 20, KickSet: "SRS+", LockResets: 15, LockTime: 30, GarbageSpeed: 20, GarbageCapMax: 8})
	want := e.garbage.queue[0].column
	before := *e.garbage.rng
	tanked := e.garbage.tank(200, 8.0, nil)
	if len(tanked) != 8 {
		t.Fatalf("tanked %d rows, want 8 (garbagecapmax)", len(tanked))
	}
	if tanked[0].column != want {
		t.Fatalf("first row column = %d, want the seeded %d", tanked[0].column, want)
	}
	if after := *e.garbage.rng; after.index-before.index != len(tanked) {
		t.Fatalf("seeded rows drew %d times, want one change-end draw per row (%d)", after.index-before.index, len(tanked))
	}
}

func zenithFatigueEngine(mod string) *Engine {
	return New(Config{Width: 10, Height: 20, Buffer: 20, KickSet: "SRS+", LockResets: 15, LockTime: 30, Zenith: true, ZenithMod: mod, ReceiveMultiplier: 1})
}

func TestZenithFatiguePushesAnUnclearableRow(t *testing.T) {
	e := zenithFatigueEngine("")
	bottom := e.board.fullHeight() - 1
	e.board.state[0][1] = &tile{mino: MinoT}
	e.board.state[bottom][0] = &tile{mino: MinoI}
	e.frame = 28799
	e.updateZenith()
	if e.board.state[0][1] == nil || e.board.state[0][1].mino != MinoT {
		t.Fatal("the row appeared before the fatigue frame")
	}
	e.frame = 28800
	e.updateZenith()
	for x := 0; x < e.board.width; x++ {
		got := e.board.state[0][x]
		if got == nil || got.mino != MinoBomb {
			t.Fatalf("bottom column %d = %v, want perma garbage", x, got)
		}
	}
	if got := e.board.state[1][1]; got == nil || got.mino != MinoT {
		t.Fatalf("row above the pushed line = %v, want the old bottom row", got)
	}
	if got := e.board.state[bottom][0]; got != nil {
		t.Fatalf("top row = %v, want it dropped", got)
	}
	if len(e.board.state) != e.board.fullHeight() {
		t.Fatalf("height = %d, want %d", len(e.board.state), e.board.fullHeight())
	}
}

func TestZenithFatigueRaisesTheReceiveMultiplier(t *testing.T) {
	cases := []struct {
		name   string
		cfg    Config
		expect float64
	}{
		{name: "plain", cfg: Config{}, expect: 1.25},
		{name: "volatile", cfg: Config{ZenithVolatile: true}, expect: 1.5},
		{name: "volatile_reversed", cfg: Config{ZenithVolatile: true, ZenithMod: "volatile_reversed"}, expect: 1.75},
	}
	for _, c := range cases {
		cfg := c.cfg
		cfg.Width, cfg.Height, cfg.Buffer = 10, 20, 20
		cfg.KickSet, cfg.LockResets, cfg.LockTime = "SRS+", 15, 30
		cfg.Zenith = true
		cfg.ReceiveMultiplier = 1
		e := New(cfg)
		e.frame = 32399
		e.applyZenithFatigue()
		if e.zenith.receiveMultiplier != 1 {
			t.Fatalf("%s: multiplier moved before the fatigue frame", c.name)
		}
		e.frame = 32400
		e.applyZenithFatigue()
		if math.Abs(e.zenith.receiveMultiplier-c.expect) > 1e-9 {
			t.Fatalf("%s: multiplier = %v, want %v", c.name, e.zenith.receiveMultiplier, c.expect)
		}
	}
}

func TestZenithFatigueUsesTheModTable(t *testing.T) {
	expert := zenithFatigueEngine("expert_reversed")
	expert.frame = 21600
	expert.applyZenithFatigue()
	if !expert.garbage.gracestillmessy {
		t.Fatal("expert_reversed missed the gracestillmessy event")
	}
	plain := zenithFatigueEngine("")
	plain.frame = 21600
	plain.applyZenithFatigue()
	if plain.garbage.gracestillmessy {
		t.Fatal("the default table fired an expert_reversed event")
	}
}

func TestZenithFatigueSetsTheMessiness(t *testing.T) {
	e := zenithFatigueEngine("duo_reversed")
	e.frame = 3600
	e.applyZenithFatigue()
	if math.Abs(e.garbage.config.messiness.Change-0.125) > 1e-9 || math.Abs(e.garbage.config.messiness.Within-0.05) > 1e-9 {
		t.Fatalf("messiness = %v/%v, want 0.125/0.05", e.garbage.config.messiness.Change, e.garbage.config.messiness.Within)
	}
}

func TestZenithSetsTheSpawnGlock(t *testing.T) {
	e := zenithFatigueEngine("")
	if e.glock != 0 {
		t.Fatalf("glock before the first update = %v, want 0", e.glock)
	}
	e.updateZenith()
	if e.zenith.floor != 1 {
		t.Fatalf("floor = %d, want 1", e.zenith.floor)
	}
	if e.glock != 240 {
		t.Fatalf("glock = %v, want 240", e.glock)
	}
	if got := e.effectiveGravity(); got != 0 {
		t.Fatalf("gravity at glock 240 = %v, want 0", got)
	}
	e.glock = 90
	if got, want := e.effectiveGravity(), 0.25*e.gravity.get(); math.Abs(got-want) > 1e-9 {
		t.Fatalf("gravity at glock 90 = %v, want %v", got, want)
	}
}

func TestGravityReversedSetsTheFloorGravity(t *testing.T) {
	e := zenithFatigueEngine("gravity_reversed")
	e.updateZenith()
	if e.zenith.floor != 1 || e.gravity.get() != 20 || e.cfg.LockTime != 24 {
		t.Fatalf("floor %d gravity %v locktime %v, want 1, 20 and 24", e.zenith.floor, e.gravity.get(), e.cfg.LockTime)
	}
	e.zenith.altitude = 60
	e.updateZenith()
	if e.zenith.floor != 2 || e.cfg.LockTime != 22 {
		t.Fatalf("floor %d locktime %v, want 2 and 22", e.zenith.floor, e.cfg.LockTime)
	}
	plain := zenithFatigueEngine("")
	plain.updateZenith()
	if plain.gravity.get() != 0 || plain.cfg.LockTime != 30 {
		t.Fatalf("plain gravity %v locktime %v, want 0 and 30", plain.gravity.get(), plain.cfg.LockTime)
	}
}

func TestZenithReviveResetsTheGlock(t *testing.T) {
	e := zenithFatigueEngine("")
	e.cfg.InfiniteStock = true
	e.glock = 0
	e.revive()
	if e.glock != 360 {
		t.Fatalf("glock after a zenith revive = %v, want 360", e.glock)
	}
	plain := New(Config{Width: 10, Height: 20, Buffer: 20, KickSet: "SRS+", LockResets: 15, LockTime: 30})
	plain.cfg.InfiniteStock = true
	plain.glock = 0
	plain.revive()
	if plain.glock != 0 {
		t.Fatalf("glock after a plain revive = %v, want 0", plain.glock)
	}
}

func TestAllspinReversedAddsAnAttackWhileTheChainIsCharged(t *testing.T) {
	attackFor := func(mod string, spin SpinType, b2b int) int {
		e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, GarbageBlocking: "combo blocking", GarbageCap: 8, HasGarbage: true, Zenith: true, ZenithMod: mod})
		for _, row := range []int{18, 19, 20} {
			for x := 0; x < 10; x++ {
				if x == 3 {
					continue
				}
				e.board.state[row][x] = &tile{mino: MinoGarbage}
			}
		}
		e.stats.B2B = b2b
		e.falling = newPiece(MinoI, e.board.width, e.board.height, e.kick)
		e.falling.rotation = 1
		e.falling.x = 1
		e.falling.y = 21.5
		e.lastSpin = spin
		e.lock(false)
		return e.Stats().GarbageAttack
	}

	if got := attackFor("allspin_reversed", SpinNormal, 5); got != 8 {
		t.Fatalf("charged chain attack = %d, want 8: the mod adds one to a spin clear", got)
	}
	if got := attackFor("", SpinNormal, 5); got != 7 {
		t.Fatalf("plain zenith attack = %d, want 7: the mod is what adds the strike", got)
	}
	if got := attackFor("allspin_reversed", SpinMini, 5); got != 4 {
		t.Fatalf("i mini attack = %d, want 4: a mini is a spin clear too", got)
	}
	if got := attackFor("allspin_reversed", SpinNormal, 1); got != 7 {
		t.Fatalf("uncharged chain attack = %d, want 7: the bonus waits for btb-1 to pass b2bcharge_at", got)
	}
}

func TestZeroLineAttackCancelsPendingGarbage(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, GarbageBlocking: "combo blocking", GarbageEntry: "instant", GarbageCap: 8, HasGarbage: true, Zenith: true, ZenithMod: "allspin_reversed", B2BChargeAt: 4})
	e.garbage.push(incomingGarbage{amount: 2, size: 1}, 0)
	before := e.garbage.size()
	e.stats.B2B = 5
	e.falling = newPiece(MinoO, e.board.width, e.board.height, e.kick)
	e.falling.x = 4
	e.falling.y = 1.5
	e.lastSpin = SpinNormal
	e.lock(false)
	if got := e.Stats().GarbageAttack; got != 2 {
		t.Fatalf("zero line streak attack = %d, want 2: a spin attack plus the mod strike, with no clear", got)
	}
	if got := e.Stats().GarbageSent; got != 0 {
		t.Fatalf("sent %d with pending rows, want 0: FightLines runs for a zero line attack too", got)
	}
	if got := e.garbage.size(); got != before-2 {
		t.Fatalf("queue holds %d rows, want %d: the attack cancelled the pending rows", got, before-2)
	}
}

func TestAllspinReversedChargesTheChainOnAZeroLineSpin(t *testing.T) {
	newEngine := func(mod string, b2b int) *Engine {
		e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, Zenith: true, ZenithMod: mod, B2BChargeAt: 4})
		e.stats.B2B = b2b
		return e
	}
	if inc, broke := newEngine("allspin_reversed", 5).updateB2B(0, SpinNormal, false); inc != 1 || broke {
		t.Fatalf("zero-line spin increment = %d (broke %v), want 1 without a break", inc, broke)
	}
	if inc, broke := newEngine("allspin_reversed", 5).updateB2B(0, SpinMini, false); inc != 1 || broke {
		t.Fatalf("zero-line mini increment = %d (broke %v), want 1 without a break", inc, broke)
	}
	if inc, broke := newEngine("allspin_reversed", 5).updateB2B(0, SpinNone, false); inc != 0 || broke {
		t.Fatalf("zero-line plain lock increment = %d (broke %v), want 0 without a break", inc, broke)
	}
	uncharged := newEngine("allspin_reversed", 4)
	if inc, broke := uncharged.updateB2B(0, SpinNormal, false); inc != 0 || broke {
		t.Fatalf("uncharged zero-line spin increment = %d (broke %v), want 0 without a break", inc, broke)
	}
	if got := uncharged.Stats().B2B; got != 4 {
		t.Fatalf("uncharged zero-line spin left btb at %d, want 4", got)
	}
	plain := newEngine("", 5)
	if inc, broke := plain.updateB2B(0, SpinNormal, false); inc != 0 || broke {
		t.Fatalf("plain room zero-line spin increment = %d (broke %v), want 0 without a break", inc, broke)
	}
	if got := plain.Stats().B2B; got != 5 {
		t.Fatalf("plain room zero-line spin left btb at %d, want 5", got)
	}
}

func TestAllspinReversedWithholdsClimbPointsAboveTheFatigueLine(t *testing.T) {
	newEngine := func(mod string, altitude float64, cleared int) *Engine {
		e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, Zenith: true, ZenithMod: mod})
		e.zenith.altitude = altitude
		e.stats.GarbageCleared = cleared
		e.zenithAwardLines(2, false)
		return e
	}
	if got := newEngine("allspin_reversed", 804, 2).zenith.climbPts; got != 0 {
		t.Fatalf("climb points above 800 = %v, want 0: the mod withholds them until five garbage rows are cleared", got)
	}
	if got := newEngine("allspin_reversed", 804, 5).zenith.climbPts; got != 2.05 {
		t.Fatalf("climb points after five garbage rows = %v, want 2.05", got)
	}
	if got := newEngine("allspin_reversed", 500, 0).zenith.climbPts; got != 2.05 {
		t.Fatalf("climb points below 800 = %v, want 2.05", got)
	}
	if got := newEngine("", 804, 0).zenith.climbPts; got != 2.05 {
		t.Fatalf("plain zenith climb points = %v, want 2.05", got)
	}
}

func TestClearedGarbageCountsBeforeTheLineAward(t *testing.T) {
	climbFor := func(cleared int) float64 {
		e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, GarbageBlocking: "none", Zenith: true, ZenithMod: "allspin_reversed"})
		e.zenith.altitude = 804
		e.stats.GarbageCleared = cleared
		for _, row := range []int{18, 19, 20} {
			for x := 0; x < 10; x++ {
				if x == 3 {
					continue
				}
				e.board.state[row][x] = &tile{mino: MinoGarbage}
			}
		}
		e.falling = newPiece(MinoI, e.board.width, e.board.height, e.kick)
		e.falling.rotation = 1
		e.falling.x = 1
		e.falling.y = 21.5
		e.lastSpin = SpinNormal
		e.lock(false)
		return e.zenith.climbPts
	}

	below := climbFor(0)
	fifth := climbFor(2)
	already := climbFor(5)
	if already == 0 {
		t.Fatalf("climb points with five rows already cleared = 0, want the awards")
	}
	if below != 0 {
		t.Fatalf("climb points while the clear is still the fourth = %v, want 0: the mod withholds them", below)
	}
	if fifth != already {
		t.Fatalf("climb points from the lock that clears the fifth row = %v, want %v: the clear counts before the line award", fifth, already)
	}
}

func TestDoubleholeReversedBlightedStrike(t *testing.T) {
	attackFor := func(blighted bool, garbageRows bool) int {
		e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, GarbageBlocking: "none", HasGarbage: true, Zenith: true, ZenithMod: "doublehole_reversed"})
		e.zenith.blighted = blighted
		mino := MinoI
		if garbageRows {
			mino = MinoGarbage
		}
		for _, row := range []int{18, 19, 20} {
			for x := 0; x < 10; x++ {
				if x == 3 {
					continue
				}
				e.board.state[row][x] = &tile{mino: mino}
			}
		}
		e.falling = newPiece(MinoI, e.board.width, e.board.height, e.kick)
		e.falling.rotation = 1
		e.falling.x = 1
		e.falling.y = 21.5
		e.lastSpin = SpinNormal
		e.lock(false)
		return e.Stats().GarbageAttack
	}

	if got := attackFor(true, false); got != 11 {
		t.Fatalf("blighted release attack = %d, want 11: the charge multiplies the strike and pays one more", got)
	}
	if got := attackFor(false, false); got != 0 {
		t.Fatalf("uncharged plain clear attack = %d, want 0: without cleared garbage this mod sends nothing", got)
	}
	if got := attackFor(true, true); got != 10 {
		t.Fatalf("blighted garbage clear attack = %d, want 10: the charge keeps the multiplier", got)
	}
}

func TestDoubleholeReversedNeverChargesTheChain(t *testing.T) {
	charged := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, Zenith: true, ZenithMod: "doublehole_reversed", B2BChargeAt: 4})
	charged.stats.B2B = 9
	if inc, broke := charged.updateB2B(4, SpinNone, false); inc != 0 || !broke {
		t.Fatalf("quad increment = %d (broke %v), want 0 with a break: this mod never charges the chain", inc, broke)
	}
	if got := charged.Stats().B2B; got != 0 {
		t.Fatalf("btb after the quad = %d, want 0", got)
	}
	plain := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, Zenith: true, ZenithMod: "allspin", B2BChargeAt: 4})
	plain.stats.B2B = 9
	if inc, _ := plain.updateB2B(4, SpinNone, false); inc != 1 {
		t.Fatalf("plain zenith quad increment = %d, want 1", inc)
	}
}

func TestDoubleholeReversedRowsTakeSixOrSevenHoles(t *testing.T) {
	e := New(Config{Seed: 7, Width: 10, Height: 20, Buffer: 20, Zenith: true, ZenithMod: "doublehole_reversed"})
	for i := 0; i < 64; i++ {
		holes := e.garbage.rowHoles(4, 1)
		if len(holes) < 6 || len(holes) > 7 {
			t.Fatalf("row %d has %d holes %v, want six or seven", i, len(holes), holes)
		}
		seen := map[int]bool{}
		for _, hole := range holes {
			if hole < 0 || hole >= e.board.width {
				t.Fatalf("row %d hole %d is off the board", i, hole)
			}
			if seen[hole] {
				t.Fatalf("row %d repeats hole %d in %v", i, hole, holes)
			}
			seen[hole] = true
		}
	}
}

func TestDoubleholeReversedTopsTheGarbageUpToFourRows(t *testing.T) {
	countFor := func(mod string) int {
		e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, HasGarbage: true, Zenith: true, ZenithMod: mod})
		e.board.insertGarbage(1, []int{4}, false, "aboveUnclearable")
		e.falling = newPiece(MinoO, e.board.width, e.board.height, e.kick)
		e.falling.x = 0
		e.falling.y = 1.5
		e.lock(false)
		return e.board.countGarbageLinesNoPerma()
	}

	if got := countFor("doublehole_reversed"); got != 4 {
		t.Fatalf("garbage rows after the lock = %d, want 4: the mod tops the stack up to four", got)
	}
	if got := countFor(""); got != 1 {
		t.Fatalf("plain zenith garbage rows after the lock = %d, want 1", got)
	}
}

func TestExpertReversedGraceDecaysOnItsOwnTable(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, Zenith: true, ZenithMod: "expert_reversed",
		ZenithGrace: []float64{0, 3.8, 3.0, 2.3, 1.7, 1.2, 0.8, 0.5, 0.5, 0.5, 0.2}})
	e.zenith.targetingGrace = 2
	e.zenith.lastAttackTime = 0
	e.frame = 60
	e.updateZenith()
	if e.zenith.targetingGrace != 1 {
		t.Fatalf("grace after 60 frames = %d, want 1: expert_reversed decays on its own table, not on TEMP_zenith_grace", e.zenith.targetingGrace)
	}
}

func TestZenithExplodedPartsKeepTheArrivalPhase(t *testing.T) {
	e := New(Config{Buffer: 20, HasGarbage: true, Zenith: true, Width: 10, Height: 20})
	e.garbage.phase = 30
	e.Tick([]Input{garbageInteraction(8, 1, 0, 0, 7)})
	e.garbage.phase = 15
	var part incomingGarbage
	var delivery int64
	for i := 0; i < 80 && len(e.garbage.queue) == 0; i++ {
		e.Tick(nil)
		if len(e.garbage.queue) > 0 {
			part = e.garbage.queue[0]
			delivery = int64(e.frame)
		}
	}
	if part.amount == 0 {
		t.Fatal("the exploded part never reached the queue")
	}
	if part.phase != 30 {
		t.Fatalf("part phase = %d, want the arrival phase 30: the client fixes the delay before the wave splits", part.phase)
	}
	if want := delivery + int64(e.cfg.GarbageSpeed); part.at != want {
		t.Fatalf("hit scheduled at %d, want %d: the part is one garbage speed window out", part.at, want)
	}
	for i := 0; i < int(e.cfg.GarbageSpeed)+1; i++ {
		e.Tick(nil)
	}
	hit := delivery + int64(e.cfg.GarbageSpeed)
	if got := e.garbage.queue[0].at; got != hit+30 {
		t.Fatalf("caution ends at %d, want %d: the window is the arrival delay", got, hit+30)
	}
}

func TestZenithFloorTrailsTheAltitudeOneFrame(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, Zenith: true, ZenithMod: "allspin"})
	e.zenith.rank = 1
	e.zenith.floor = 1
	e.zenith.altitude = 49.5
	e.zenith.bonusRemaining = 30
	e.updateZenith()
	if e.zenith.altitude <= 50 {
		t.Fatalf("altitude after one update = %v, want it past 50", e.zenith.altitude)
	}
	if e.zenith.floor != 1 {
		t.Fatalf("floor = %d on the frame the altitude crosses 50, want 1: the client measures the floor before the climb", e.zenith.floor)
	}
	e.updateZenith()
	if e.zenith.floor != 2 {
		t.Fatalf("floor one update later = %d, want 2", e.zenith.floor)
	}
}
func TestAllSpinDupePushesAWoundRow(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, Zenith: true, ZenithAllSpin: true, GarbageHoleSize: 1})
	e.lastSpin = SpinNone
	e.allSpinClear(2, MinoO)
	if len(e.wounds) != 0 {
		t.Fatalf("wound rows after one clear = %d, want 0", len(e.wounds))
	}
	e.allSpinClear(2, MinoO)
	if len(e.wounds) != 1 {
		t.Fatalf("wound rows after the repeated clear = %d, want 1", len(e.wounds))
	}
	wound := e.wounds[0]
	if want := 5 + e.zenith.floor; wound.amt != want {
		t.Fatalf("wound timer = %d, want %d", wound.amt, want)
	}
	woundY := -1
	for y := range e.board.state {
		for x := range e.board.state[y] {
			if e.board.state[y][x] == wound.hole {
				woundY = y
			}
		}
	}
	if woundY < 0 {
		t.Fatal("the wound row is not on the board")
	}
	holes, perma := 0, 0
	for x := range e.board.state[woundY] {
		switch e.board.state[woundY][x].mino {
		case MinoGarbage:
			holes++
		case MinoBomb:
			perma++
		}
	}
	if holes != e.cfg.GarbageHoleSize || perma != e.board.width-holes {
		t.Fatalf("wound row holds %d garbage and %d perma cells, want %d and %d", holes, perma, e.cfg.GarbageHoleSize, e.board.width-holes)
	}
	e.allSpinClear(3, MinoT)
	if got, want := e.wounds[0].amt, 5+e.zenith.floor-1; got != want {
		t.Fatalf("wound timer after one clear = %d, want %d", got, want)
	}
	for i := 0; i < 5+e.zenith.floor; i++ {
		e.allSpinClear(i+4, MinoI)
	}
	if len(e.wounds) != 1 {
		t.Fatalf("wound rows before the timer runs out = %d, want 1", len(e.wounds))
	}
	e.progressWounds()
	if len(e.wounds) != 0 {
		t.Fatalf("wound rows after the timer = %d, want 0", len(e.wounds))
	}
	garbage, empty := 0, 0
	for x := range e.board.state[woundY] {
		switch cell := e.board.state[woundY][x]; {
		case cell == nil:
			empty++
		case cell.mino == MinoGarbage:
			garbage++
		default:
			t.Fatalf("wound row cell %d = %v, want clearable garbage", x, cell)
		}
	}
	if garbage != e.board.width-1 || empty != 1 {
		t.Fatalf("resolved wound row holds %d garbage and %d empty cells, want %d and 1", garbage, empty, e.board.width-1)
	}
}

func TestResolvedWoundRowEmptiesEveryHole(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20})
	hole := e.board.pushWoundRow([]int{0, 9})
	if hole == nil {
		t.Fatal("the wound row came back without a hole tile")
	}
	e.board.resolveWound(hole)
	for x := 0; x < e.board.width; x++ {
		cell := e.board.state[0][x]
		switch x {
		case 0, 9:
			if cell != nil {
				t.Fatalf("hole cell %d = %v, want empty: every hole of the row empties", x, cell)
			}
		default:
			if cell == nil || cell.mino != MinoGarbage {
				t.Fatalf("cell %d = %v, want clearable garbage", x, cell)
			}
		}
	}
}

func TestUnclearablePushDrawsNoGarbageRng(t *testing.T) {
	for _, doublehole := range []bool{false, true} {
		e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, Zenith: true, ZenithDoublehole: doublehole})
		before := e.garbage.rng.value
		index := e.garbage.rng.index
		e.pushUnclearableLine()
		if e.garbage.rng.value != before || e.garbage.rng.index != index {
			t.Fatalf("doublehole=%v: the perma push moved the rng from %d to %d: it passes an empty column list, so not even the doublehole coin runs", doublehole, before, e.garbage.rng.value)
		}
		for x := 0; x < e.board.width; x++ {
			cell := e.board.state[0][x]
			if cell == nil || cell.mino != MinoBomb {
				t.Fatalf("doublehole=%v: bottom row cell %d = %v, want perma garbage across the row", doublehole, x, cell)
			}
		}
	}
}

func TestAllspinReversedDupePushesTwentyRowsAndDropsClutch(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, Zenith: true, ZenithAllSpin: true, ZenithMod: "allspin_reversed", GarbageHoleSize: 1, Clutch: true})
	e.lastSpin = SpinNone
	e.allSpinClear(1, MinoO)
	e.allSpinClear(1, MinoO)
	if len(e.wounds) != 20 {
		t.Fatalf("wound rows for allspin_reversed = %d, want 20", len(e.wounds))
	}
	if e.cfg.Clutch {
		t.Fatal("allspin_reversed keeps clutch on: a dupe turns it off")
	}
}

func TestExpertReversedGrowsTheReceiveMultiplierAfterAQuietFloor(t *testing.T) {
	newEngine := func(mod string) *Engine {
		e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, Zenith: true, ZenithMod: mod, ReceiveMultiplier: 1})
		e.zenith.altitude = 60
		e.zenith.floor = 2
		e.zenith.lastFloorChange = 0
		return e
	}
	e := newEngine("expert_reversed")
	e.frame = 3600
	e.updateZenith()
	if e.zenith.receiveMultiplier != 1 {
		t.Fatalf("multiplier at frame 3600 = %v, want 1: the window is closed until 3600 frames pass", e.zenith.receiveMultiplier)
	}
	e.frame = 3601
	e.updateZenith()
	if math.Abs(e.zenith.receiveMultiplier-(1+0.005/60)) > 1e-12 {
		t.Fatalf("multiplier after one quiet frame = %v, want %v", e.zenith.receiveMultiplier, 1+0.005/60)
	}
	plain := newEngine("allspin")
	plain.frame = 4000
	plain.updateZenith()
	if plain.zenith.receiveMultiplier != 1 {
		t.Fatalf("plain room multiplier = %v, want 1: only expert_reversed grows it", plain.zenith.receiveMultiplier)
	}
}

func TestVolatileReversedSeedsTheColumnRegister(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, Zenith: true, ZenithMod: "volatile_reversed"})
	g := e.garbage
	if len(g.ahead) != 2 {
		t.Fatalf("ahead = %v, want the two seeded columns", g.ahead)
	}
	first, second := g.ahead[0], g.ahead[1]
	if first < 2 || first > 7 || second < 2 || second > 7 {
		t.Fatalf("ahead = %v, want both columns inside 2..7", g.ahead)
	}
	if first == second {
		t.Fatalf("ahead = %v, want two different columns", g.ahead)
	}
	if !g.hasLastColumn || g.lastColumn != first {
		t.Fatalf("lastColumn = %d (set %v), want the register front %d", g.lastColumn, g.hasLastColumn, first)
	}
	plain := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, Zenith: true, ZenithMod: "allspin"})
	if len(plain.garbage.ahead) != 0 {
		t.Fatalf("ahead = %v in a room without the mod, want nothing queued", plain.garbage.ahead)
	}
}

func TestVolatileReversedRowsTakeTheQueuedColumn(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, Zenith: true, ZenithMod: "volatile_reversed"})
	g := e.garbage
	g.ahead = []int{4, 7}
	g.lastColumn = 4
	g.hasLastColumn = true
	column := g.nextColumn()
	if column != 7 {
		t.Fatalf("column = %d, want the column queued ahead of the new choice", column)
	}
	if len(g.ahead) != 2 || g.ahead[0] != 7 {
		t.Fatalf("ahead = %v, want the register shifted to start at 7", g.ahead)
	}
	if g.lastColumn != 7 {
		t.Fatalf("lastColumn = %d, want the register front 7", g.lastColumn)
	}
}

func TestZenithGravityRaisesTheFallSpeedByFloor(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, Zenith: true, ZenithMod: "gravity", ZenithGravity: true})
	e.zenith.altitude = 50
	e.zenith.floor = 1
	e.gravity.value = 0.02
	e.cfg.LockTime = 30
	e.updateZenith()
	if e.zenith.floor != 2 {
		t.Fatalf("floor = %d, want 2", e.zenith.floor)
	}
	if e.gravity.value != 0.32 {
		t.Fatalf("gravity = %v, want 0.02 plus the second floor's 0.3", e.gravity.value)
	}
	if e.cfg.LockTime != 29 {
		t.Fatalf("lock time = %v, want the second floor's 29", e.cfg.LockTime)
	}
}
