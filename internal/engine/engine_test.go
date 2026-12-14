package engine

import (
	"math"
	"strings"
	"testing"
)

func TestHardDropWithoutFallingPieceIsIgnored(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20})
	e.falling = nil
	e.Tick([]Input{{Type: "keydown", Key: "hardDrop"}})
	if got := e.Stats().Inputs; got != 0 {
		t.Fatalf("inputs = %d, want 0", got)
	}
	if got := e.Stats().Pieces; got != 0 {
		t.Fatalf("pieces = %d, want 0", got)
	}
}

func TestZeroLockOptionsAreHonoured(t *testing.T) {
	e := New(Config{Buffer: 20, Seed: 1, LockResets: 0, LockTime: 0})
	if e.cfg.LockResets != 0 || e.cfg.LockTime != 0 {
		t.Fatalf("zero lock options became resets=%d time=%v, want 0 and 0", e.cfg.LockResets, e.cfg.LockTime)
	}
	e.falling = newPiece(MinoO, e.board.width, e.board.height, e.kick)
	if !e.shouldLock() {
		t.Fatal("a room with no lock resets must lock the piece on the first reset")
	}
	d := New(Config{Buffer: 20, Seed: 1, LockResets: -1, LockTime: -1})
	if d.cfg.LockResets != 15 || d.cfg.LockTime != 30 {
		t.Fatalf("negative lock options became resets=%d time=%v, want the client defaults 15 and 30", d.cfg.LockResets, d.cfg.LockTime)
	}
}

func TestFirstBag(t *testing.T) {
	q := newQueue(1234, "")
	want := []Mino{MinoI, MinoT, MinoJ, MinoS, MinoO, MinoL, MinoZ}
	for i, w := range want {
		if got := q.next(); got != w {
			t.Fatalf("piece %d = %s, want %s", i, got, w)
		}
	}
}

func TestClearLine(t *testing.T) {
	b := newBoard(10, 20, 20)
	for x := 0; x < 10; x++ {
		b.state[0][x] = &tile{mino: MinoI}
	}
	b.state[1][3] = &tile{mino: MinoGarbage}
	lines, garbage := b.clearLines()
	if lines != 1 || garbage != 0 {
		t.Fatalf("lines=%d garbage=%d", lines, garbage)
	}
	if b.state[0][3].mino != MinoGarbage {
		t.Fatal("row did not fall")
	}
}

func TestInsertGarbage(t *testing.T) {
	b := newBoard(10, 20, 20)
	b.insertGarbage(2, []int{4}, false, "aboveUnclearable")
	for y := 0; y < 2; y++ {
		if b.state[y][4] != nil {
			t.Fatalf("hole at y=%d is filled", y)
		}
		if b.state[y][0] == nil {
			t.Fatalf("garbage missing at y=%d", y)
		}
	}
	if len(b.state) != b.fullHeight() {
		t.Fatalf("height changed to %d", len(b.state))
	}
}

func TestSpawn(t *testing.T) {
	p := newPiece(MinoI, 10, 20, kickTableFor("SRS+"))
	if p.x != 3 || p.y != 22.04 {
		t.Fatalf("spawn = %d,%.2f", p.x, p.y)
	}
}

func TestSpawnInheritsSafeLock(t *testing.T) {
	e := New(Config{Buffer: 20, Handling: Handling{SafeLock: true}})
	e.falling.safeLock = 7
	e.initiatePiece(MinoT, false, false)
	if e.falling.safeLock != 7 {
		t.Fatalf("safeLock = %d, want 7", e.falling.safeLock)
	}
	e.falling.safeLock = 3
	e.initiatePiece(MinoZ, true, false)
	if e.falling.safeLock != 3 {
		t.Fatalf("hold safeLock = %d, want 3", e.falling.safeLock)
	}
}

func TestSpawnAppliesDCDAfterWallHit(t *testing.T) {
	e := New(Config{Buffer: 20, Handling: Handling{ARR: 2, DAS: 6.6, DCD: 2.7}})
	e.input.lDAS = 6.6
	e.input.lARR = 1.5
	e.flags |= flagStateWall
	e.initiatePiece(MinoT, false, false)
	if diff := e.input.lDAS - (6.6 - 2.7); diff > 1e-9 || diff < -1e-9 {
		t.Fatalf("lDAS = %v, want %v", e.input.lDAS, 6.6-2.7)
	}
	if e.input.lARR != 2 {
		t.Fatalf("lARR = %v, want 2", e.input.lARR)
	}
}

func TestIRSTapRotatesOnSpawn(t *testing.T) {
	e := New(Config{Buffer: 20, Seed: 5, ARE: 4, DisplayHold: true, Handling: Handling{IRS: "tap", IHS: "tap"}})
	e.falling.y = 1
	e.lock(false)
	if e.spawnDelay == 0 {
		t.Fatal("expected spawn delay")
	}
	e.Tick([]Input{{Type: "keydown", Key: "rotateCW"}})
	for i := 0; i < 5 && e.spawnDelay > 0; i++ {
		e.Tick(nil)
	}
	if e.falling.rotation == 0 {
		t.Fatalf("IRS did not rotate spawn (rotation=%d)", e.falling.rotation)
	}
}

func TestIHSTakesPrecedenceOverIRSOnSpawn(t *testing.T) {
	e := New(Config{Buffer: 20, Seed: 5, ARE: 4, DisplayHold: true, Handling: Handling{IRS: "tap", IHS: "tap"}})
	e.falling.y = 1
	e.lock(false)
	if e.spawnDelay == 0 {
		t.Fatal("expected spawn delay")
	}
	e.Tick([]Input{
		{Type: "keydown", Key: "hold"},
		{Type: "keydown", Key: "rotateCCW"},
	})
	for i := 0; i < 5 && e.spawnDelay > 0; i++ {
		e.Tick(nil)
	}
	if !e.hasHeld {
		t.Fatal("IHS did not hold the spawned piece")
	}
	if e.falling.rotation == 0 {
		t.Fatalf("IRS did not rotate the piece drawn by IHS (rotation=%d)", e.falling.rotation)
	}
}

func TestReviveClearsPendingGarbage(t *testing.T) {
	e := New(Config{Buffer: 20, Seed: 7, Stock: 1})
	e.garbage.receive(int64(e.frame), incomingGarbage{amount: 3, size: 1, cid: 1, gameid: 2})
	if got := e.garbage.size(); got != 3 {
		t.Fatalf("pending garbage = %d, want 3", got)
	}
	e.revive()
	if got := e.garbage.size(); got != 0 {
		t.Fatalf("pending garbage after revive = %d, want 0", got)
	}
}

func TestShiftAccumulatorPausesDuringARE(t *testing.T) {
	e := New(Config{Buffer: 20, Seed: 11, ARE: 8, AllowHardDrop: true, Handling: Handling{ARR: 2, DAS: 1}})
	e.Tick([]Input{{Type: "keydown", Key: "moveRight", Hoisted: true}})
	for i := 0; i < 5; i++ {
		e.Tick(nil)
	}
	e.Tick([]Input{{Type: "keydown", Key: "hardDrop"}})
	if e.spawnDelay == 0 {
		t.Fatalf("expected to be inside ARE (dead=%v frame=%d)", e.dead, e.frame)
	}
	arr := e.input.rARR
	for i := 0; i < 4; i++ {
		e.Tick(nil)
	}
	if e.input.rARR != arr {
		t.Fatalf("ARR advanced during ARE: %v -> %v", arr, e.input.rARR)
	}
}

func TestKickTableSelection(t *testing.T) {
	if got := kickTableFor("SRS-X"); len(got.Kicks["02"]) == 0 || got.Kicks["02"][0] != [2]int{1, 0} {
		t.Fatalf("SRS-X table not selected: %v", got.Kicks["02"])
	}
	if got := kickTableFor("SRS"); got.Kicks["02"][0] != data.SRSPlus.Kicks["02"][0] {
		t.Fatalf("unknown kickset should fall back to SRS+")
	}
}

func TestSpinClearedWhenPieceFallsOneRow(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20})
	e.falling.y = 5.9
	e.lastSpin = SpinNormal
	e.internalFall(0.2)
	if e.LastSpin() != SpinNormal {
		t.Fatalf("spin should survive a partial-row fall, got %s", e.LastSpin())
	}
	e.internalFall(1)
	if e.LastSpin() != SpinNone {
		t.Fatalf("spin should clear after crossing a row, got %s", e.LastSpin())
	}
}

func TestLockoutWhenPieceLocksAboveTheField(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, AllowHardDrop: true})
	e.falling.x = 0
	e.falling.y = 21.5
	e.lock(false)
	if !e.Dead() {
		t.Fatal("piece locked entirely above the field without clearing; want topout")
	}
}

func TestNoLockoutOptionPreventsLockoutTopout(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, AllowHardDrop: true, NoLockout: true})
	e.falling.x = 0
	e.falling.y = 21.5
	e.lock(false)
	if e.Dead() {
		t.Fatal("nolockout is set; want survival")
	}
}

func TestLockoutAfterLineClearNeedsNoClutch(t *testing.T) {
	newEngine := func(clutch bool) *Engine {
		e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, AllowHardDrop: true, Clutch: clutch})
		for x := 2; x < 10; x++ {
			e.board.state[20][x] = &tile{mino: MinoGarbage}
		}
		e.falling.x = 0
		e.falling.y = 21.5
		return e
	}
	e1 := newEngine(true)
	e1.lock(false)
	if e1.Dead() {
		t.Fatal("a line clear with clutch enabled must allow the lockout")
	}
	e2 := newEngine(false)
	e2.lock(false)
	if !e2.Dead() {
		t.Fatal("a line clear without clutch must still top out")
	}
}

func TestTankTakesGarbageHittingOnTheLockFrame(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, HasGarbage: true})
	e.garbage.receive(100, incomingGarbage{amount: 2, size: 1, cid: 1, gameid: 2})
	e.garbage.pump(140)
	if tanked := e.garbage.tank(140, 8, nil); len(tanked) != 0 {
		t.Fatalf("tanked %d rows, want 0: an unconfirmed attack is never active", len(tanked))
	}
	e.garbage.confirm(1, 2, 140)
	e.garbage.pump(159)
	if tanked := e.garbage.tank(159, 8, nil); len(tanked) != 0 {
		t.Fatalf("tanked %d rows before the hit at 160, want 0", len(tanked))
	}
	e.garbage.pump(160)
	if tanked := e.garbage.tank(161, 8, nil); len(tanked) != 2 {
		t.Fatalf("tanked %d rows after the hit, want 2", len(tanked))
	}
}

func TestPhaseDelaysTheSpawnByTwoHits(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, HasGarbage: true, GarbageSpeed: 20, GarbagePhase: 60})
	e.garbage.receive(100, incomingGarbage{amount: 2, size: 1})
	e.garbage.pump(120)
	e.garbage.pump(180)
	if tanked := e.garbage.tank(239, 8, nil); len(tanked) != 0 {
		t.Fatalf("tanked %d rows before the spawn at 240, want 0", len(tanked))
	}
	e.garbage.pump(240)
	if tanked := e.garbage.tank(241, 8, nil); len(tanked) != 2 {
		t.Fatalf("tanked %d rows after the spawn, want 2", len(tanked))
	}
}

func TestTankFollowsTheBoardItIsBuilding(t *testing.T) {
	heights := [10]int{3, 0, 7, 2, 5, 1, 8, 4, 6, 0}
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, HasGarbage: true, GarbageEntry: "instant", GarbageCap: 8, GarbageSpeed: 20, Messiness: Messiness{Change: 0.1, Within: 1, NoSame: true}})
	for x := 0; x < 10; x++ {
		for y := 0; y < heights[x]; y++ {
			e.board.state[y][x] = &tile{mino: MinoI}
		}
	}
	e.garbage.favor = -43
	e.garbage.receive(0, incomingGarbage{amount: 4, size: 1})
	e.garbage.pump(20)
	e.tankNow()
	if rows := e.board.garbageRows(); rows != 4 {
		t.Fatalf("board has %d garbage rows, want 4", rows)
	}
	for i, want := range []int{2, 7, 1, 7} {
		y := 3 - i
		hole := -1
		for x := 0; x < e.board.width; x++ {
			if e.board.state[y][x] == nil {
				hole = x
			}
		}
		if hole != want {
			t.Fatalf("row %d has its hole at %d, want %d: the client pushes each row into the board before it picks the column of the next one", i, hole, want)
		}
	}
}

func TestTankTakesThreeOffTheCancelStreakPerRow(t *testing.T) {
	for _, c := range []struct {
		entry string
		want  int
	}{
		{"instant", 4},
		{"delayed", 10},
		{"continuous", 10},
	} {
		e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, HasGarbage: true, GarbageEntry: c.entry, GarbageCap: 8, GarbageSpeed: 20})
		e.cancelStreak = 10
		e.garbage.receive(0, incomingGarbage{amount: 2, size: 1})
		e.garbage.pump(20)
		e.tankNow()
		if e.cancelStreak != c.want {
			t.Fatalf("%s entry: cancel streak is %d after a two row tank, want %d: only instant rows count as taken", c.entry, e.cancelStreak, c.want)
		}
	}
}
func TestSpawnOnTheFlushFrameIsTakenByTheNextFlush(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, HasGarbage: true, GarbageEntry: "instant", GarbagePhase: 60, GarbageCap: 8, GarbageSpeed: 20})
	e.garbage.receive(0, incomingGarbage{amount: 2, size: 1})
	e.falling = nil
	e.spawnDelay = 140
	e.areIssued = 100
	e.tankPending = true
	for i := 0; i < 140; i++ {
		e.Tick(nil)
	}
	if got := e.board.garbageRows(); got != 0 {
		t.Fatalf("tanked %d rows in the spawn frame, want 0: the status pump runs after the lock", got)
	}
	if got := e.garbage.size(); got != 2 {
		t.Fatalf("queue holds %d rows, want 2", got)
	}
	e.spawnDelay = 1
	e.tankPending = true
	e.Tick(nil)
	if got := e.board.garbageRows(); got != 2 {
		t.Fatalf("tanked %d rows on the next flush, want 2", got)
	}
}

func TestHitQueuedAfterTheARETanksOnItsFlushFrame(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, HasGarbage: true, GarbageEntry: "instant", GarbageCap: 8, GarbageSpeed: 20})
	e.falling = nil
	e.spawnDelay = 27
	e.areIssued = 6
	e.tankPending = true
	for i := 0; i < 7; i++ {
		e.Tick(nil)
	}
	e.garbage.receive(int64(e.frame), incomingGarbage{amount: 2, size: 1})
	for i := 0; i < 20; i++ {
		e.Tick(nil)
	}
	if e.frame != 27 {
		t.Fatalf("frame %d, want 27", e.frame)
	}
	if got := e.board.garbageRows(); got != 2 {
		t.Fatalf("tanked %d rows on the ARE flush frame, want 2: the hit was queued after the ARE action", got)
	}
}

func TestGarbageQueueHoldsBackLaterAttacks(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, HasGarbage: true, GarbageQueue: true})
	e.garbage.receive(60,
		incomingGarbage{amount: 2, size: 1},
		incomingGarbage{amount: 2, size: 1},
	)
	tanked := e.garbage.tank(100, 8, nil)
	if len(tanked) != 2 {
		t.Fatalf("tanked %d rows, want 2: only the front attack may advance when garbage is queued", len(tanked))
	}
	if got := e.garbage.size(); got != 2 {
		t.Fatalf("queue holds %d rows, want 2: the second attack stays behind the front", got)
	}
	tanked = e.garbage.tank(101, 8, nil)
	if len(tanked) != 2 {
		t.Fatalf("tanked %d rows on the next lock, want 2 once the front attack is consumed", len(tanked))
	}
	if got := e.garbage.size(); got != 0 {
		t.Fatalf("queue holds %d rows, want 0", got)
	}
}

func TestGarbageQueueClearsLaterAttackOnceFront(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, HasGarbage: true, GarbageQueue: true})
	e.garbage.receive(60,
		incomingGarbage{amount: 1, size: 1},
		incomingGarbage{amount: 1, size: 1},
	)
	if lines := e.garbage.tank(100, 1, nil); len(lines) != 1 {
		t.Fatalf("tanked %d rows, want 1: the cap limits the front attack", len(lines))
	}
	if got := e.garbage.size(); got != 1 {
		t.Fatalf("queue holds %d rows, want 1", got)
	}
	if lines := e.garbage.tank(101, 8, nil); len(lines) != 1 {
		t.Fatalf("tanked %d rows, want 1: the second attack is available as soon as it reaches the front", len(lines))
	}
}

func TestGarbageStaysQueuedWhilePaused(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, HasGarbage: true, GarbageEntry: "continuous", GarbageARE: 1})
	e.areLines = []pendingGarbageLine{{size: 1, column: 3}}
	e.areLockedUntil = 0
	before := e.board.garbageRows()
	e.paused = true
	e.processGarbageARE()
	if got := e.board.garbageRows(); got != before {
		t.Fatalf("garbage rose while paused: %d rows, want %d", got, before)
	}
	if len(e.areLines) != 1 {
		t.Fatalf("queued rows drained while paused: %d left, want 1", len(e.areLines))
	}
}

func TestClampAttack(t *testing.T) {
	for _, tc := range []struct {
		attack, cap, want int
	}{
		{attack: 8, cap: 0, want: 8},
		{attack: 8, cap: 3, want: 3},
		{attack: 1, cap: 3, want: 1},
		{attack: 0, cap: 3, want: 0},
		{attack: 8, cap: 20, want: 8},
		{attack: -1, cap: 3, want: -1},
	} {
		if got := clampAttack(tc.attack, tc.cap); got != tc.want {
			t.Fatalf("clampAttack(%d, %d) = %d, want %d", tc.attack, tc.cap, got, tc.want)
		}
	}
}

func TestGarbageReceivedCountsDirectedAttackAtConfirm(t *testing.T) {
	e := New(Config{Buffer: 20, HasGarbage: true, Opponents: []int64{7}})
	e.Tick([]Input{garbageInteraction(4, 1, 3, 0, 7)})
	if got := e.Stats().GarbageReceive; got != 0 {
		t.Fatalf("received %d at the arrival, want 0: a directed attack counts once it is confirmed", got)
	}
	e.Tick([]Input{garbageConfirm(4, 1, 3, 0, 7)})
	if got := e.Stats().GarbageReceive; got != 4 {
		t.Fatalf("received %d after the confirm, want 4", got)
	}
}

func TestDeadEngineStillCountsTheRoundsGarbageConfirms(t *testing.T) {
	e := New(Config{Buffer: 20, HasGarbage: true, Opponents: []int64{7}})
	e.Tick([]Input{garbageInteraction(7, 1, 3, 0, 7)})
	e.die("garbagesmash")
	e.Tick([]Input{garbageConfirm(7, 1, 3, 0, 7)})
	if got := e.Stats().GarbageReceive; got != 7 {
		t.Fatalf("received %d after a confirm past the death, want 7: the round keeps its ledger", got)
	}
}

func TestZenithReceivedCountsAtConfirm(t *testing.T) {
	e := New(Config{Zenith: true, Buffer: 20, HasGarbage: true, Opponents: []int64{7}})
	e.Tick([]Input{garbageInteraction(4, 1, 3, 0, 7)})
	if got := e.Stats().GarbageReceive; got != 0 {
		t.Fatalf("received %d before the confirm, want 0: zenith counts at delivery", got)
	}
	e.Tick([]Input{garbageConfirm(4, 1, 3, 0, 7)})
	if got := e.Stats().GarbageReceive; got != 4 {
		t.Fatalf("received %d after the confirm, want 4", got)
	}
}

func TestGarbageReceivedCountsPostCancelAmount(t *testing.T) {
	e := New(Config{Buffer: 20, HasGarbage: true, Opponents: []int64{7}, GarbageBlocking: "combo blocking"})
	e.Tick([]Input{garbageInteraction(5, 1, 3, 0, 7)})
	cancelledRows := 0
	if _, cancelled := e.garbage.cancelUnits(int64(e.frame), 2); true {
		for _, c := range cancelled {
			cancelledRows += c.amount
		}
	}
	if cancelledRows != 2 {
		t.Fatalf("cancelled %d rows, want 2", cancelledRows)
	}
	e.Tick([]Input{garbageConfirm(5, 1, 3, 0, 7)})
	if got := e.Stats().GarbageReceive; got != 3 {
		t.Fatalf("received %d after the confirm, want 3: the cancelled rows are gone before the count", got)
	}
}

func TestGarbageReceivedCountsUnconfirmedAttackImmediately(t *testing.T) {
	e := New(Config{Buffer: 20, HasGarbage: true, Opponents: []int64{7}})
	e.Tick([]Input{garbageInteraction(6, 1, 0, 0, 7)})
	if got := e.Stats().GarbageReceive; got != 6 {
		t.Fatalf("received %d, want 6", got)
	}
}

func TestFullTopRowTopsOutWhenGarbagePushes(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, HasGarbage: true})
	y := e.board.fullHeight() - 1
	for x := 0; x < 10; x++ {
		e.board.state[y][x] = &tile{mino: MinoGarbage}
	}
	e.garbage.receive(-100, incomingGarbage{amount: 1, size: 1})
	e.tankPending = true
	e.flushTank()
	if !e.Dead() {
		t.Fatal("pushing garbage into a full top row must top out")
	}
}

func TestGarbageInsertedAboveUnclearableBombs(t *testing.T) {
	b := newBoard(10, 20, 20)
	for x := 0; x < 10; x++ {
		if x != 3 {
			b.state[5][x] = &tile{mino: MinoGarbage}
		}
		b.state[5][3] = &tile{mino: MinoBomb}
	}
	b.insertGarbage(1, []int{7}, false, "aboveUnclearable")
	if b.state[6] == nil || b.state[6][0] == nil || b.state[6][0].mino != MinoGarbage {
		t.Fatalf("garbage row not inserted above the bomb row")
	}
	if b.state[5][3] == nil || b.state[5][3].mino != MinoBomb {
		t.Fatalf("bomb row moved or was overwritten")
	}
}

func TestGarbageInsertedAboveStackWhenRequested(t *testing.T) {
	b := newBoard(10, 20, 20)
	b.state[3][0] = &tile{mino: MinoT}
	b.insertGarbage(1, []int{9}, false, "aboveStack")
	if b.state[4][0] == nil || b.state[4][9] != nil {
		t.Fatalf("garbage not inserted directly above the stack")
	}
	if b.state[3][0] == nil || b.state[3][0].mino != MinoT {
		t.Fatalf("stack moved")
	}
}

func garbageConfirm(amount, size, cid, ackiid int, gameid int64) Input {
	return Input{Type: "ige", IGE: IGEData{
		Type: "interaction_confirm",
		Data: IGEInner{Type: "garbage", Amount: amount, Size: size, CID: cid, AckIID: ackiid, GameID: gameid},
	}}
}

func garbageInteraction(amount, size, cid, ackiid int, gameid int64) Input {
	return Input{Type: "ige", IGE: IGEData{
		Type: "interaction",
		Data: IGEInner{Type: "garbage", Amount: amount, Size: size, CID: cid, AckIID: ackiid, GameID: gameid},
	}}
}

func TestGarbageSizeDefaultsToHoleSize(t *testing.T) {
	e := New(Config{Buffer: 20, HasGarbage: true, GarbageHoleSize: 2})
	e.Tick([]Input{garbageInteraction(1, 0, 0, 0, 0)})
	if len(e.garbage.queue) != 1 || e.garbage.queue[0].size != 2 {
		t.Fatalf("size = %v, want default hole size 2", e.garbage.queue)
	}
}

func TestPassthroughCancelRequiresAckMode(t *testing.T) {
	for _, tc := range []struct {
		mode string
		want int
	}{
		{"zero", 0},
		{"consistent", 0},
		{"none", 4},
	} {
		e := New(Config{Buffer: 20, HasGarbage: true, Passthrough: true, PassthroughMode: tc.mode, Opponents: []int64{7}})
		e.igeh.send(4)
		e.Tick([]Input{garbageInteraction(4, 1, 1, 0, 7)})
		if got := e.garbage.size(); got != tc.want {
			t.Fatalf("mode %q: queued %d, want %d", tc.mode, got, tc.want)
		}
	}
}

func TestAbsoluteCapClampsIncomingGarbage(t *testing.T) {
	e := New(Config{Buffer: 20, HasGarbage: true, GarbageAbsoluteCap: 5})
	e.Tick([]Input{garbageInteraction(10, 1, 0, 0, 0)})
	if got := e.garbage.size(); got != 5 {
		t.Fatalf("queued %d, want 5", got)
	}
}

func garbageEntryConfig(entry string, are int) Config {
	return Config{
		Seed:         1,
		Width:        10,
		Height:       20,
		Buffer:       20,
		HasGarbage:   true,
		GarbageSpeed: 20,
		GarbageCap:   8,
		GarbageEntry: entry,
		GarbageARE:   are,
	}
}

func TestRisingGarbageShovesFallingPieceUp(t *testing.T) {
	e := New(garbageEntryConfig("instant", 5))
	e.falling = newPiece(MinoO, e.board.width, e.board.height, e.kick)
	cell := e.falling.absolute()[0]
	for _, c := range e.falling.absolute() {
		if c[1] < cell[1] {
			cell = c
		}
	}
	e.board.state[cell[1]][cell[0]] = &tile{mino: MinoGarbage}
	y := e.falling.y
	e.pushUpFallingIfNeeded()
	if e.Dead() {
		t.Fatal("a piece blocked by a rising row must be shoved up, not topped out")
	}
	if e.falling.y != y+1 {
		t.Fatalf("piece y = %v, want %v", e.falling.y, y+1)
	}
}

func TestDelayedGarbageEntersOnARESchedule(t *testing.T) {
	e := New(garbageEntryConfig("delayed", 3))
	e.garbage.receive(-100, incomingGarbage{amount: 3, size: 1})
	e.tankPending = true
	e.flushTank()
	if len(e.delayedLines) != 3 {
		t.Fatalf("scheduled %d lines, want 3", len(e.delayedLines))
	}
	for i, line := range e.delayedLines {
		if want := int64(3 * (i + 1)); line.due != want {
			t.Fatalf("line %d due = %d, want %d", i, line.due, want)
		}
	}
	if got := e.board.garbageRows(); got != 0 {
		t.Fatalf("garbage rows before the ARE = %d, want 0", got)
	}
	for frame := 1; frame <= 9; frame++ {
		e.frame = frame
		e.processGarbageARE()
		if want := int(frame / 3); e.board.garbageRows() != want {
			t.Fatalf("frame %d: garbage rows = %d, want %d", frame, e.board.garbageRows(), want)
		}
	}
}

func TestContinuousGarbageWaitsForARE(t *testing.T) {
	e := New(garbageEntryConfig("continuous", 4))
	e.garbage.receive(-100, incomingGarbage{amount: 2, size: 1})
	e.tankPending = true
	e.flushTank()
	if len(e.areLines) != 2 {
		t.Fatalf("queued %d lines, want 2", len(e.areLines))
	}
	if e.areLockedUntil != 4 {
		t.Fatalf("locked until %d, want 4", e.areLockedUntil)
	}
	for _, tc := range []struct {
		frame int
		rows  int
		until int64
	}{
		{3, 0, 4},
		{4, 1, 8},
		{7, 1, 8},
		{8, 2, 12},
	} {
		e.frame = tc.frame
		e.processGarbageARE()
		if got := e.board.garbageRows(); got != tc.rows {
			t.Fatalf("frame %d: garbage rows = %d, want %d", tc.frame, got, tc.rows)
		}
		if e.areLockedUntil != int64(tc.until) {
			t.Fatalf("frame %d: locked until %d, want %d", tc.frame, e.areLockedUntil, tc.until)
		}
	}
}

func TestGarbageAREBumpKeepsAnExplicitZero(t *testing.T) {
	for _, bump := range []int{0, 1, 12} {
		cfg := garbageEntryConfig("continuous", 12)
		cfg.GarbageAREBump = bump
		if got := New(cfg).garbageAREBump; got != bump {
			t.Fatalf("are bump %d became %d", bump, got)
		}
	}
}

func TestARSCenterColumnUsesShapeOrigin(t *testing.T) {
	kt := kickTableFor("ARS")
	if kt.CenterColumn == nil {
		t.Fatal("ARS must carry a center_column table")
	}
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, KickSet: "ARS"})
	locX, locY := 4, 10.5
	fromRot := 0
	fromOff := kt.offset(MinoT, fromRot)
	shapeDX := shapeOf(MinoT).DX
	for _, tc := range []struct {
		ex, sy int
		want   bool
	}{
		{0, 0, true},
		{-1, 0, false},
		{1, -1, false},
		{-1, 1, false},
	} {
		e.board = newBoard(e.board.width, e.board.height, e.board.buffer)
		clientRow := int(math.Ceil(float64(e.board.fullHeight()) - locY - float64(fromOff[1]) + float64(tc.sy)))
		row := e.board.fullHeight() - 1 - clientRow
		col := locX + shapeDX - fromOff[0] + tc.ex
		e.board.state[row][col] = &tile{mino: MinoGarbage}
		if got := kt.centerColumnRejects(MinoT, fromRot, locX, locY, e.board); got != tc.want {
			t.Fatalf("rule (%d,%d) at board cell (%d,%d): rejected = %v, want %v", tc.ex, tc.sy, col, row, got, tc.want)
		}
	}
}

func TestTraceWithoutFallingPiece(t *testing.T) {
	e := New(Config{Buffer: 20, Seed: 1})
	var buf strings.Builder
	e.SetTrace(&buf)
	e.falling = nil
	e.traceTick()
	if !strings.HasPrefix(buf.String(), "F 0 ") {
		t.Fatalf("trace = %q", buf.String())
	}
}

func TestLockSchedulesSpawnWithoutRelocking(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, ARE: 4, LockTime: 1000, NoLockout: true})
	e.falling = newPiece(MinoO, e.board.width, e.board.height, e.kick)
	e.lock(false)
	if e.falling != nil {
		t.Fatal("the locked piece must be released while the ARE counts down")
	}
	if e.spawnDelay != 4 {
		t.Fatalf("spawn delay = %d, want 4", e.spawnDelay)
	}
	for i := 0; i < 3; i++ {
		e.Tick(nil)
	}
	if got := e.stats.Pieces; got != 1 {
		t.Fatalf("pieces after the ARE = %d, want 1", got)
	}
	cells := 0
	for y := 0; y < e.board.fullHeight(); y++ {
		for x := 0; x < e.board.width; x++ {
			if e.board.state[y][x] != nil {
				cells++
			}
		}
	}
	if cells != 4 {
		t.Fatalf("board cells = %d, want 4", cells)
	}
}

func TestQueuedRowsCancelBeforeAttackGoesOut(t *testing.T) {
	e := New(garbageEntryConfig("continuous", 4))
	e.garbage.receive(-100, incomingGarbage{amount: 3, size: 1})
	e.tankPending = true
	e.flushTank()
	if len(e.areLines) != 3 {
		t.Fatalf("queued %d lines, want 3", len(e.areLines))
	}
	if left, _ := e.cancelQueuedRows(2); left != 0 {
		t.Fatalf("leftover attack = %d, want 0", left)
	}
	if len(e.areLines) != 1 {
		t.Fatalf("queued %d lines after cancel, want 1", len(e.areLines))
	}
	if left, _ := e.cancelQueuedRows(2); left != 1 {
		t.Fatalf("leftover attack = %d, want 1", left)
	}
	if len(e.areLines) != 0 {
		t.Fatalf("queued %d lines after cancel, want 0", len(e.areLines))
	}
}

func TestAwaitedSpawnSkipsBlockoutCheck(t *testing.T) {
	blocked := func() *Engine {
		e := New(garbageEntryConfig("instant", 5))
		e.board.state[21][3] = &tile{mino: MinoGarbage}
		e.irsPending = 1
		return e
	}
	queue := blocked()
	queue.initiatePiece(MinoT, false, false)
	if !queue.Dead() {
		t.Fatal("a queue spawn must top out on a blocked spawn position before its IRS rotation applies")
	}
	awaited := blocked()
	awaited.initiatePiece(MinoT, false, true)
	if awaited.Dead() {
		t.Fatal("a spawn resumed after the ARE wait must apply IRS before the blockout check")
	}
	if awaited.falling.rotation != 1 {
		t.Fatalf("rotation = %d, want 1", awaited.falling.rotation)
	}
}

func TestIRSHoldRotatesOnlyWhileKeyHeld(t *testing.T) {
	e := New(Config{Buffer: 20, Seed: 5, ARE: 4, DisplayHold: true, Handling: Handling{IRS: "hold"}})
	e.falling.y = 1
	e.lock(false)
	if e.spawnDelay == 0 {
		t.Fatal("expected spawn delay")
	}
	e.Tick([]Input{{Type: "keydown", Key: "rotateCW"}})
	for i := 0; i < 5 && e.spawnDelay > 0; i++ {
		e.Tick(nil)
	}
	if e.falling.rotation == 0 {
		t.Fatalf("held rotate key did not rotate spawn (rotation=%d)", e.falling.rotation)
	}
}

func TestIRSHoldIgnoresReleasedKey(t *testing.T) {
	e := New(Config{Buffer: 20, Seed: 5, ARE: 4, DisplayHold: true, Handling: Handling{IRS: "hold"}})
	e.falling.y = 1
	e.lock(false)
	e.Tick([]Input{{Type: "keydown", Key: "rotateCW"}})
	e.Tick([]Input{{Type: "keyup", Key: "rotateCW"}})
	for i := 0; i < 5 && e.spawnDelay > 0; i++ {
		e.Tick(nil)
	}
	if e.falling.rotation != 0 {
		t.Fatalf("released rotate key rotated spawn (rotation=%d)", e.falling.rotation)
	}
}

func TestIHSHoldHoldsOnSpawn(t *testing.T) {
	e := New(Config{Buffer: 20, Seed: 5, ARE: 4, DisplayHold: true, Handling: Handling{IHS: "hold"}})
	e.falling.y = 1
	e.lock(false)
	e.Tick([]Input{{Type: "keydown", Key: "hold"}})
	for i := 0; i < 5 && e.spawnDelay > 0; i++ {
		e.Tick(nil)
	}
	if !e.hasHeld {
		t.Fatal("held hold key did not trigger IHS")
	}
}

func TestGarbageBlockingNoneKeepsQueuedRows(t *testing.T) {
	for _, tc := range []struct {
		blocking string
		queued   int
		sent     int
	}{
		{"combo blocking", 0, 0},
		{"none", 2, 2},
	} {
		e := New(Config{Buffer: 20, GarbageBlocking: tc.blocking, GarbageCap: 8})
		e.garbage.receive(-100, incomingGarbage{amount: 2, size: 1})
		events, _ := e.fightLines([]int{2})
		if got := e.garbage.size(); got != tc.queued {
			t.Fatalf("blocking %q: queued %d, want %d", tc.blocking, got, tc.queued)
		}
		if tc.sent == 0 {
			if len(events) != 0 {
				t.Fatalf("blocking %q: events %v, want none sent", tc.blocking, events)
			}
			continue
		}
		if len(events) != 1 || events[0] != tc.sent {
			t.Fatalf("blocking %q: events %v, want [%d]", tc.blocking, events, tc.sent)
		}
	}
}

func TestHandheldHalvesOnlyNormalSpins(t *testing.T) {
	cfg := Config{SpinBonuses: "handheld"}
	if got := damageCalc(2, SpinNormal, MinoS, 0, 0, 0, 0, true, cfg); got != 2 {
		t.Fatalf("normal spin double: got %v, want 2", got)
	}
	if got := damageCalc(2, SpinMini, MinoS, 0, 0, 0, 0, true, cfg); got != 1 {
		t.Fatalf("mini spin double: got %v, want 1", got)
	}
	if got := damageCalc(2, SpinNormal, MinoT, 0, 0, 0, 0, true, cfg); got != 4 {
		t.Fatalf("t spin double: got %v, want 4", got)
	}
}

func TestB2BIncrementCountsTheAllClearBonus(t *testing.T) {
	cases := []struct {
		name  string
		lines int
		spin  SpinType
		clear bool
		cfg   Config
		want  int
	}{
		{"single", 1, SpinNone, false, Config{}, 0},
		{"quad", 4, SpinNone, false, Config{}, 1},
		{"spin clear", 1, SpinNormal, false, Config{}, 1},
		{"allclear single", 1, SpinNone, true, Config{AllClearB2B: 1, AllClearB2BDupes: true}, 1},
		{"allclear quad keeps both", 4, SpinNone, true, Config{AllClearB2B: 1, AllClearB2BDupes: true}, 2},
		{"allclear quad dedupes", 4, SpinNone, true, Config{AllClearB2B: 1, AllClearB2BDupes: false}, 1},
		{"allclear quad dedupes at bonus", 4, SpinNone, true, Config{AllClearB2B: 2, AllClearB2BDupes: false}, 2},
		{"allclear single dedupes", 1, SpinNone, true, Config{AllClearB2B: 2, AllClearB2BDupes: false}, 2},
	}
	for _, c := range cases {
		if got := b2bIncrement(c.lines, c.spin, c.clear, c.cfg); got != c.want {
			t.Fatalf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
}

func TestAllClearB2BSendsGatesTheBonus(t *testing.T) {
	if got := damageCalc(4, SpinNone, MinoI, 1, 2, 0, 0, true, Config{}); got != 5 {
		t.Fatalf("quad with b2b: got %v, want 5", got)
	}
	if got := damageCalc(4, SpinNone, MinoI, 1, 2, 0, 0, false, Config{}); got != 4 {
		t.Fatalf("allclear-only chain: got %v, want 4", got)
	}
}

func TestB2BExtrasDoublesQuadBonus(t *testing.T) {
	if got := damageCalc(4, SpinNone, MinoI, 1, 2, 0, 0, true, Config{B2BExtras: true}); got != 6 {
		t.Fatalf("quad with extras: got %v, want 6", got)
	}
	if got := damageCalc(2, SpinNormal, MinoT, 1, 2, 0, 0, true, Config{B2BExtras: true}); got != 6 {
		t.Fatalf("t-spin double with extras: got %v, want 6", got)
	}
	if got := damageCalc(2, SpinNone, MinoI, 1, 2, 0, 0, true, Config{B2BExtras: true}); got != 2 {
		t.Fatalf("plain double with extras: got %v, want 2", got)
	}
}

func TestCornerSpinDetection(t *testing.T) {
	build := func(bonuses string, floating bool) *Engine {
		e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, SpinBonuses: bonuses})
		e.falling.symbol = MinoJ
		e.falling.rotation = 0
		e.falling.x = 3
		e.falling.y = 4
		floor := int(math.Floor(e.falling.y))
		if !floating {
			for _, b := range e.falling.blocks() {
				e.board.state[floor-2-b[1]][e.falling.x+b[0]] = &tile{mino: MinoJ}
			}
		}
		for i, corner := range data.CornerTable["j"][0] {
			if i == 3 {
				continue
			}
			e.board.state[floor-1-corner[1]][e.falling.x+corner[0]+1] = &tile{mino: MinoJ}
		}
		return e
	}
	if got := build("handheld", false).detectSpin(kickResult{}); got != SpinNormal {
		t.Fatalf("handheld j in a three-corner slot: got %s, want normal", got)
	}
	if got := build("handheld", true).detectSpin(kickResult{}); got != SpinNone {
		t.Fatalf("handheld j that can still fall: got %s, want none", got)
	}
	if got := build("T-spins", false).detectSpin(kickResult{}); got != SpinNone {
		t.Fatalf("T-spins mode must ignore non-T pieces: got %s, want none", got)
	}
}

func TestBufferSetsTheStackHeight(t *testing.T) {
	for _, buf := range []int{20, 8, 0} {
		e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: buf})
		if got := e.board.fullHeight(); got != 20+buf {
			t.Fatalf("buffer %d: stack height %d, want %d", buf, got, 20+buf)
		}
		if e.falling == nil || e.falling.y != 22.04 {
			t.Fatalf("buffer %d: spawn %v, want y 22.04: the client always spawns 2.04 rows above the field (boardbuffer probe: B=20 y=18.000001, B=8 y=6.020001, B=0 y=-2.04)", buf, e.falling)
		}
	}
}

func TestNextWillTankMatchesClientBlockingModes(t *testing.T) {
	cases := []struct {
		blocking string
		lines    int
		attack   int
		want     bool
	}{
		{"combo blocking", 0, 0, true},
		{"combo blocking", 1, 0, false},
		{"combo blocking", 0, 3, false},
		{"limited blocking", 0, 0, true},
		{"limited blocking", 1, 0, true},
		{"limited blocking", 0, 3, true},
		{"none", 0, 0, true},
		{"none", 1, 0, true},
		{"none", 0, 3, true},
		{"", 0, 0, true},
	}
	for _, tc := range cases {
		got := nextWillTankState(Config{GarbageBlocking: tc.blocking}, tc.lines, tc.attack)
		if got != tc.want {
			t.Fatalf("%q lines=%d attack=%d: tank now %v, want %v", tc.blocking, tc.lines, tc.attack, got, tc.want)
		}
	}
}

func TestBombsDetonateTheColumnBelow(t *testing.T) {
	b := newBoard(10, 20, 20)
	for y := 0; y <= 5; y++ {
		b.state[y][4] = &tile{mino: MinoBomb}
	}
	b.state[0][5] = &tile{mino: MinoBomb}
	b.explodeBombs([][2]int{{4, 6}})
	for y := 0; y <= 5; y++ {
		if b.state[y][4] == nil || b.state[y][4].mino != MinoGarbage {
			t.Fatalf("row %d: a bomb touching the stack turns every cell below it clearable", y)
		}
	}
	if b.state[0][5] == nil || b.state[0][5].mino != MinoBomb {
		t.Errorf("a bomb in another column stays a bomb")
	}
}

func TestBombsStayUntilAPieceTouchesThem(t *testing.T) {
	e := New(Config{Buffer: 20, Width: 10, HasGarbage: true, UseBombs: true, AllowHardDrop: true})
	e.board.insertGarbage(1, []int{3}, e.cfg.UseBombs, "aboveUnclearable")
	bombs := 0
	for x := 0; x < 10; x++ {
		if c := e.board.state[0][x]; c != nil && c.mino == MinoBomb {
			bombs++
		}
	}
	if bombs != 1 {
		t.Fatalf("a bombs row is solid except for the perma hole cell, got %d perma cells", bombs)
	}
	e.board.explodeBombs([][2]int{{0, 1}})
	if c := e.board.state[0][0]; c == nil || c.mino != MinoGarbage {
		t.Errorf("a piece above the bomb column clears it: %v", c)
	}
}

func TestBombsNeedUseBombsToDetonate(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, HasGarbage: true})
	e.board.pushPermaGarbage(nil)
	e.falling = newPiece(MinoO, e.board.width, e.board.height, e.kick)
	e.falling.x = 4
	e.falling.y = 2.5
	e.lock(false)
	for x := 0; x < 10; x++ {
		if c := e.board.state[0][x]; c == nil || c.mino != MinoBomb {
			t.Fatalf("cell %d: a lock over perma garbage must not detonate it without usebombs, got %v", x, c)
		}
	}

	e = New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, HasGarbage: true, UseBombs: true})
	e.board.pushPermaGarbage(nil)
	e.falling = newPiece(MinoO, e.board.width, e.board.height, e.kick)
	e.falling.x = 4
	e.falling.y = 2.5
	e.lock(false)
	for x := 4; x <= 5; x++ {
		if c := e.board.state[0][x]; c == nil || c.mino != MinoGarbage {
			t.Fatalf("cell %d: usebombs detonates the column under the placed blocks, got %v", x, c)
		}
	}
	if c := e.board.state[0][0]; c == nil || c.mino != MinoBomb {
		t.Fatalf("an untouched column stays perma, got %v", c)
	}
}

func TestStockReviveResumesAfterTheStampedWait(t *testing.T) {
	death := func(frame int, tickFrame int64) int {
		e := New(Config{Buffer: 20, Seed: 5, Stock: 1, Width: 10, Height: 20})
		for i := 0; i < e.board.fullHeight(); i++ {
			for x := 0; x < e.board.width; x++ {
				e.board.state[i][x] = &tile{mino: MinoT}
			}
		}
		e.frame = frame
		e.tickFrame = tickFrame
		e.die("topout")
		if e.dead {
			t.Fatal("a stocked death must not stay dead")
		}
		if !e.paused {
			t.Fatal("a stocked death must pause the engine")
		}
		start := e.frame
		for i := 0; i < 200 && e.paused; i++ {
			e.Tick(nil)
		}
		if e.paused {
			t.Fatal("revive never happened")
		}
		return e.frame - start
	}

	if got := death(10, 10); got != 90 {
		t.Fatalf("a death stamped in the frame body revived after %d frames, want 90", got)
	}
	if got := death(9, 10); got != 89 {
		t.Fatalf("a death stamped before the counter advanced revived after %d frames, want 89", got)
	}
}

func TestSpawnSlamNeedsVersion17(t *testing.T) {
	cfg := func(version int) Config {
		return Config{
			Seed: 5, Width: 10, Height: 20, Buffer: 20, Version: version,
			AllowHardDrop: true,
			Handling:      Handling{SDF: 41},
		}
	}
	old := New(cfg(16))
	old.input.keys.softDrop = true
	old.initiatePiece(MinoT, false, false)
	if old.falling.y != 22.04 {
		t.Fatalf("version 16 spawn y = %.2f, want 22.04: an old client does not slam a fresh piece", old.falling.y)
	}
	modern := New(cfg(17))
	modern.input.keys.softDrop = true
	modern.initiatePiece(MinoT, false, false)
	if modern.falling.y >= 22.04 {
		t.Fatalf("version 17 spawn y = %.2f, want the piece slammed to the floor", modern.falling.y)
	}
}

func hardDropScoreFor(version int, softDrop bool, y float64) int {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, Version: version, AllowHardDrop: true})
	e.falling = newPiece(MinoO, e.board.width, e.board.height, e.kick)
	e.falling.y = y
	e.input.keys.softDrop = softDrop
	before := e.stats.Score
	e.hardDrop()
	return e.stats.Score - before
}

func TestHardDropSoftDropBonusCountsFallenRows(t *testing.T) {
	marginal := hardDropScoreFor(16, true, 2.04) - hardDropScoreFor(16, true, 1.04)
	if want := int(scoreHardDrop + scoreSoftDrop); marginal != want {
		t.Fatalf("soft dropping over one extra row scored %d, want %d: the client adds HARDDROP and SOFTDROP inside the fall loop", marginal, want)
	}
	if marginal := hardDropScoreFor(16, false, 2.04) - hardDropScoreFor(16, false, 1.04); marginal != int(scoreHardDrop) {
		t.Fatalf("one extra row without soft drop scored %d, want %d", marginal, int(scoreHardDrop))
	}
	if marginal := hardDropScoreFor(17, true, 2.04) - hardDropScoreFor(17, true, 1.04); marginal != int(scoreHardDrop) {
		t.Fatalf("version 17 soft drop scored %d per row, want %d: the bonus only exists before version 17", marginal, int(scoreHardDrop))
	}
	if got := hardDropScoreFor(16, true, 1.04); got != 0 {
		t.Fatalf("a hard drop that fell no rows while soft dropping scored %d, want 0", got)
	}
}

func fillBoardToTop(e *Engine) {
	for i := 0; i < e.board.fullHeight(); i++ {
		for x := 0; x < e.board.width; x++ {
			e.board.state[i][x] = &tile{mino: MinoT}
		}
	}
}

func reviveCfg() Config {
	return Config{Buffer: 20, Seed: 5, Stock: 1, Width: 10, Height: 20, DisplayHold: true}
}

func TestLockoutReviveHoldsTheFirstPiece(t *testing.T) {
	e := New(reviveCfg())
	fillBoardToTop(e)
	e.die("topout")
	for i := 0; i < 200 && e.paused; i++ {
		e.Tick(nil)
	}
	if e.paused {
		t.Fatal("revive never happened")
	}
	if e.held == "" {
		t.Fatal("a lockout leaves the action flag clear, so the client holds the first piece after the revive")
	}
	if e.stats.Holds != 1 {
		t.Fatalf("holds = %d, want 1", e.stats.Holds)
	}
}

func TestBlockoutReviveKeepsTheHoldEmpty(t *testing.T) {
	e := New(reviveCfg())
	fillBoardToTop(e)
	e.initiatePiece(MinoO, false, false)
	if !e.paused {
		t.Fatal("a spawn blocked by the stack must end the game")
	}
	for i := 0; i < 200 && e.paused; i++ {
		e.Tick(nil)
	}
	if e.held != "" {
		t.Fatalf("held %q: a blockout flips the action flag, so the revive must not hold", e.held)
	}
}

func TestDelayedGarbageRisesDuringAStockRevive(t *testing.T) {
	e := New(reviveCfg())
	fillBoardToTop(e)
	e.die("topout")
	due := int64(e.frame) + 5
	e.delayedLines = []pendingGarbageLine{{due: due, size: e.board.width - 1, column: 4}}
	for i := 0; i < 200 && e.paused; i++ {
		e.Tick(nil)
		if int64(e.frame) >= due && len(e.delayedLines) != 0 {
			t.Fatalf("frame %d: a delayed row whose wait elapsed must rise even while the revive is frozen", e.frame)
		}
	}
	if len(e.delayedLines) != 0 {
		t.Fatalf("%d delayed rows survived the revive pause", len(e.delayedLines))
	}
}

func TestLockoutDeathIsTopoutEvenAfterGarbage(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, AllowHardDrop: true})
	e.lastWasAttack = true
	e.falling.x = 0
	e.falling.y = 21.5
	e.lock(false)
	if !e.Dead() {
		t.Fatal("piece locked entirely above the field; want a death")
	}
	if got := e.DeathReason(); got != "topout" {
		t.Fatalf("lockout reason = %q, want %q", got, "topout")
	}
}

func TestGarbagePushUpDeathIsTopout(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, AllowHardDrop: true})
	top := e.board.fullHeight() - 1
	for y := 0; y < top; y++ {
		for x := 0; x < e.board.width; x++ {
			e.board.state[y][x] = &tile{mino: MinoGarbage}
		}
	}
	e.lastWasAttack = true
	e.pushUpFallingIfNeeded()
	if !e.Dead() {
		t.Fatal("a piece that cannot be shoved up; want a death")
	}
	if got := e.DeathReason(); got != "topout" {
		t.Fatalf("push-up reason = %q, want %q", got, "topout")
	}
}

func TestGarbageRowFullDeathIsGarbagesmash(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, AllowHardDrop: true})
	top := e.board.fullHeight() - 1
	for x := 0; x < e.board.width; x++ {
		e.board.state[top][x] = &tile{mino: MinoGarbage}
	}
	e.enterGarbageLine(1, 0, nil, true)
	if !e.Dead() {
		t.Fatal("a garbage row onto a full top row; want a death")
	}
	if got := e.DeathReason(); got != "garbagesmash" {
		t.Fatalf("row-full reason = %q, want %q", got, "garbagesmash")
	}
}

func TestTopoutIsClearRewritesTheReason(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, TopoutIsClear: true})
	top := e.board.fullHeight() - 1
	for x := 0; x < e.board.width; x++ {
		e.board.state[top][x] = &tile{mino: MinoGarbage}
	}
	e.enterGarbageLine(1, 0, nil, true)
	if got := e.DeathReason(); got != "topout_clear" {
		t.Fatalf("row-full reason = %q, want %q", got, "topout_clear")
	}
}

func TestPieceCellsSitOnTheClientRow(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20})
	rows := func(m Mino, y float64) int {
		p := newPiece(m, e.board.width, e.board.height, e.kick)
		p.rotation = 3
		p.y = y
		mask := 0
		for _, c := range p.absolute() {
			mask |= 1 << uint(c[1])
		}
		return mask
	}
	if got, want := rows(MinoI5, 21.286), 0b11111<<18; got != want {
		t.Fatalf("i5 cells = %#b, want %#b: a piece whose rows sit on dy 2 is one row above a dy 1 piece at the same y", got, want)
	}
	if got, want := rows(MinoI, 21.286), 0b1111<<18; got != want {
		t.Fatalf("i cells = %#b, want %#b", got, want)
	}
}

func TestLockedPieceCountsBeforeTheSpawnBlockout(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20})
	for y := e.board.fullHeight() - 20; y < e.board.fullHeight(); y++ {
		for x := 1; x < e.board.width; x++ {
			e.board.state[y][x] = &tile{mino: MinoGarbage}
		}
	}
	e.falling = newPiece(MinoO, e.board.width, e.board.height, e.kick)
	e.falling.x = 3
	e.falling.y = 1.5
	e.lock(false)
	if !e.Dead() {
		t.Fatal("a spawn into a full stack; want a death")
	}
	if got := e.stats.Pieces; got != 1 {
		t.Fatalf("pieces after the blockout = %d, want 1: the client counts the piece it locked", got)
	}
}

func TestLockBeforeTheClosingFallSpawnsOneTickEarlier(t *testing.T) {
	resting := func() *Engine {
		e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20, ARE: 4, NoLockout: true})
		e.falling = newPiece(MinoO, e.board.width, e.board.height, e.kick)
		return e
	}

	frameBody := resting()
	frameBody.lock(false)
	if frameBody.spawnDelay != 4 {
		t.Fatalf("frame body lock spawn delay = %d, want 4", frameBody.spawnDelay)
	}

	subframe := resting()
	subframe.inSubframe = true
	subframe.lock(false)
	if subframe.spawnDelay != 3 {
		t.Fatalf("subframe lock spawn delay = %d, want 3", subframe.spawnDelay)
	}

	hardInSubframe := resting()
	hardInSubframe.inSubframe = true
	hardInSubframe.lock(true)
	if hardInSubframe.spawnDelay != 3 {
		t.Fatalf("hard drop inside a subframe advance spawn delay = %d, want 3, not two fewer", hardInSubframe.spawnDelay)
	}
}

func TestZenithDamageWaitsForTheGarbagePhase(t *testing.T) {
	e := New(Config{Seed: 5, Width: 10, Height: 20, Buffer: 20, HasGarbage: true, Zenith: true,
		GarbageEntry: "instant", GarbageCap: 8, GarbageBlocking: "combo blocking",
		Opponents: []int64{7}, Gravity: 0.05, LockTime: 30, LockResets: 15})
	for f := 0; f < 60; f++ {
		var in []Input
		if f == 0 {
			in = append(in, garbageInteraction(1, 1, 0, 0, 7))
		}
		e.Tick(in)
	}
	if e.stats.GarbageReceive == 0 {
		t.Fatal("the zenith round must receive damage")
	}
	if got := e.garbage.phase; got != 150 {
		t.Fatalf("garbagephase derived at rank 1 = %d, want 150", got)
	}
	if got := e.board.garbageRows(); got != 0 {
		t.Fatalf("zenith damage rose %d board rows inside one garbagephase window, want 0", got)
	}
}

func TestZenithRankRaisesAltitudeAndShrinksThePhase(t *testing.T) {
	e := New(Config{Seed: 5, Width: 10, Height: 20, Buffer: 20, HasGarbage: true, Zenith: true,
		GarbageBlocking: "combo blocking", Opponents: []int64{7}})
	e.zenith.climbPts = 5
	e.Tick(nil)
	if e.zenith.rank < 2 {
		t.Fatalf("rank after promotion = %v, want at least 2", e.zenith.rank)
	}
	if got := e.garbage.phase; got != 150 {
		t.Fatalf("garbagephase at floor level 1 = %d, want 150", got)
	}
	e.zenith.altitude = 310
	e.Tick(nil)
	if got := e.garbage.phase; got != 105 {
		t.Fatalf("garbagephase at floor level 4 = %d, want 105", got)
	}
	for f := 0; f < 600; f++ {
		e.Tick(nil)
	}
	if e.zenith.altitude <= 310 {
		t.Fatalf("altitude stayed at %v, want it climbing", e.zenith.altitude)
	}
}

func TestOpenerBonusCancelsTheQueuedPacketAfterTheRisingRow(t *testing.T) {
	e := New(Config{Buffer: 20, HasGarbage: true, Opponents: []int64{7}, GarbageBlocking: "combo blocking", OpenerPhase: 14})
	e.stats.Pieces = 2
	e.areLines = append(e.areLines, pendingGarbageLine{size: 1, column: 3})
	e.garbage.queue = append(e.garbage.queue, incomingGarbage{amount: 1, size: 1, cid: 9})
	if remain, _ := e.fightLines([]int{1}); len(remain) != 0 {
		t.Fatalf("attack of 1 with the opener bonus left %v to send, want nothing", remain)
	}
	if len(e.areLines) != 0 {
		t.Fatalf("rising rows left %d, want 0", len(e.areLines))
	}
	if got := e.garbage.size(); got != 0 {
		t.Fatalf("queued units left %d, want 0", got)
	}
}

func TestAttackWithoutTheOpenerBonusCancelsOneUnit(t *testing.T) {
	e := New(Config{Buffer: 20, HasGarbage: true, Opponents: []int64{7}, GarbageBlocking: "combo blocking", OpenerPhase: 14})
	e.stats.Pieces = 40
	e.areLines = append(e.areLines, pendingGarbageLine{size: 1, column: 3})
	e.garbage.queue = append(e.garbage.queue, incomingGarbage{amount: 1, size: 1, cid: 9})
	if remain, _ := e.fightLines([]int{1}); len(remain) != 0 {
		t.Fatalf("attack of 1 left %v to send, want nothing", remain)
	}
	if got := e.garbage.size(); got != 1 {
		t.Fatalf("queued units left %d, want 1", got)
	}
}
