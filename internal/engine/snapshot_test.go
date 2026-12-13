package engine

import (
	"encoding/json"
	"reflect"
	"testing"
)

func testConfig() Config {
	return Config{
		Seed: 424242, GarbageSeed: 77,
		Width: 10, Height: 20, Buffer: 20,
		Passthrough:  true,
		Opponents:    []int64{42},
		GarbageSpeed: 20, GarbageCap: 8, GarbageCapMax: 40,
		Messiness:     Messiness{Change: 1},
		AllowHardDrop: true, Allow180: true,
	}
}

func scriptedInputs(frame int) []Input {
	var in []Input
	switch frame % 11 {
	case 0:
		in = append(in, Input{Type: "keydown", Key: "moveLeft", Subframe: 0.1})
	case 1:
		in = append(in, Input{Type: "keyup", Key: "moveLeft", Subframe: 0.4})
	case 3:
		in = append(in, Input{Type: "keydown", Key: "rotateCW", Subframe: 0.2})
	case 4:
		in = append(in, Input{Type: "keyup", Key: "rotateCW", Subframe: 0.6})
	case 7:
		in = append(in, Input{Type: "keydown", Key: "softDrop", Subframe: 0.0})
	case 8:
		in = append(in, Input{Type: "keyup", Key: "softDrop", Subframe: 0.2})
	}
	if frame%5 == 2 {
		in = append(in, Input{Type: "keydown", Key: "hardDrop", Subframe: 0.5})
	}
	if frame%13 == 6 {
		in = append(in, Input{Type: "keydown", Key: "hold", Subframe: 0.3})
	}
	if frame == 40 {
		in = append(in, Input{Type: "ige", IGE: IGEData{
			Type: "interaction",
			Data: IGEInner{Type: "garbage", Amount: 3, Size: 1, IID: 1, GameID: 42, AckIID: 0},
		}})
	}
	if frame == 90 {
		in = append(in, Input{Type: "ige", IGE: IGEData{
			Type: "interaction_confirm",
			Data: IGEInner{Type: "garbage", Amount: 3, Size: 1, IID: 1, GameID: 42},
		}})
	}
	return in
}

func advance(t *testing.T, e *Engine, from, to int) {
	t.Helper()
	for f := from; f < to; f++ {
		e.Tick(scriptedInputs(f))
	}
}

func TestSnapshotRoundTripContinuesIdentically(t *testing.T) {
	e1 := New(testConfig())
	advance(t, e1, 0, 120)

	raw, err := json.Marshal(e1.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	var decoded Snapshot
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	e2, err := Restore(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(e1.Snapshot(), e2.Snapshot()) {
		t.Fatalf("restored state differs\n e1=%+v\n e2=%+v", e1.Snapshot(), e2.Snapshot())
	}

	for f := 120; f < 420; f++ {
		in := scriptedInputs(f)
		e1.Tick(in)
		e2.Tick(in)
		if f%25 == 0 {
			s1, s2 := e1.Snapshot(), e2.Snapshot()
			if !reflect.DeepEqual(s1, s2) {
				t.Fatalf("diverged at frame %d", f)
			}
			if s1.Dead != s2.Dead || s1.DeadFrame != s2.DeadFrame {
				t.Fatalf("death state diverged at frame %d", f)
			}
		}
	}
	if !e1.Dead() && e1.Stats().Pieces == 0 {
		t.Fatal("script never placed a piece")
	}
}

func TestSnapshotRestoresWoundAndAllSpinState(t *testing.T) {
	e := New(Config{Seed: 1, Width: 10, Height: 20, Buffer: 20})
	e.lastClearCount = 2
	e.lastClearPiece = MinoT
	e.lastClearSpin = "spin"
	e.lastClearWasDupe = true
	hole := e.board.pushWoundRow([]int{4})
	if hole == nil {
		t.Fatal("wound row has no hole tile")
	}
	e.wounds = append(e.wounds, woundTimer{hole: hole, amt: 7})

	e2, err := Restore(e.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(e.Snapshot(), e2.Snapshot()) {
		t.Fatalf("restored snapshot differs\n e1=%+v\n e2=%+v", e.Snapshot(), e2.Snapshot())
	}
	if !e2.board.hasTile(e2.wounds[0].hole) {
		t.Fatal("restored wound does not point at a board tile")
	}

	e.Tick(nil)
	e2.Tick(nil)
	if !reflect.DeepEqual(e.Snapshot(), e2.Snapshot()) {
		t.Fatal("wound state diverged after a tick")
	}
}

func TestSnapshotRestoresRuntimeQueueAndZenithState(t *testing.T) {
	e := New(Config{
		Seed: 1, Width: 10, Height: 20, Buffer: 20,
		HasGarbage: true, Opponents: []int64{7},
		CollectAttacks: true, Passthrough: true, PassthroughMode: "zero",
	})
	e.queue.seenI5 = true
	e.queue.noSZO = true
	e.lastLockX, e.lastLockY = 3, 7
	e.tankPending = true
	e.cancelStreak = 9
	e.stock = 2
	e.paused = true
	e.duoPause = true
	e.pauseFrames = 4
	e.spawnDelay = 5
	e.areIssued = 42
	e.irsPending = 2
	e.ihsPending = true
	e.inSubframe = true
	e.noMove = true
	e.lastClearCount = 2
	e.lastClearPiece = MinoT
	e.lastClearSpin = "spin"
	e.lastClearWasDupe = true
	e.falling = newPiece(MinoT, e.board.width, e.board.height, e.kick)
	e.falling.keys = 5
	e.delayedLines = []pendingGarbageLine{{due: 10, size: 2, column: 3, holes: []int{3, 4}}}
	e.areLines = []pendingGarbageLine{{size: 1, column: 5, holes: []int{5}}}

	e.garbage.hesitated = []incomingGarbage{{amount: 1, size: 1, cid: 2, gameid: 7, status: garbageSpawn, active: true}}
	e.garbage.exploding = []scheduledGarbage{{at: 100, item: incomingGarbage{amount: 3, size: 1, cid: 4, gameid: 7}}}
	e.garbage.favor = 4
	e.garbage.grace = 2
	e.garbage.gracestillmessy = true
	e.garbage.altitude = 12.5
	e.garbage.windupUntil = 88
	e.igeh.sent = []Attack{{Target: 7, IID: 1, AckIID: 2, Amount: 3, X: 4, Y: 5}}
	e.zenith = zenithState{
		rank: 12.5, climbPts: 0.75, altitude: 43, peakRank: 14, maxRank: 15,
		rankLockedUntil: 200, promotionFatigue: 2, lastPromote: true,
		bonusRemaining: 1.5, targetingGrace: 3, floor: 4,
		lastCancel: 10, lastAttackTime: 11, maxMessy: true, blighted: true,
		lastFloorChange: 12, receiveMultiplier: 1.25, staleTime: 13, stalePieces: 14,
		quadCols: []int{1, 2}, ljCols: []int{3}, szCols: []int{4, 5},
		szSick:            []Mino{MinoS, MinoZ},
		allyIncapacitated: true, incapacitated: true, aloneSince: 15,
		reviveLevel: 2, revives: 1, revivesTotal: 3, revivesMaxOfBoth: 2,
		revivePrompts: []revivePrompt{{
			id: "quad", rank: "F", label: "Clear a Quad", labelType: 1,
			count: 1, target: 1, complete: false, locked: true, stunned: false,
		}},
		promptStartTime: 16, highestRevive: 44,
		quadBuckets: []int{6}, spinBuckets: []string{"t"},
		reviveOtherAt: 17, reviveSelfAt: 18, lastPieceTime: 19,
		top3RowsSince: 20, hasTop3RowsSince: true,
		noGarbageSince: 21, hasNoGarbageSince: true,
		noRevive: true, bonusFromAlly: 0.5, totalBonus: 2.5,
		lastDoublePiece: MinoO,
	}
	hole := e.board.pushWoundRow([]int{4})
	if hole == nil {
		t.Fatal("wound row has no hole tile")
	}
	e.wounds = append(e.wounds, woundTimer{hole: hole, amt: 7})

	e2, err := Restore(e.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(e.Snapshot(), e2.Snapshot()) {
		t.Fatalf("restored snapshot differs\n e1=%+v\n e2=%+v", e.Snapshot(), e2.Snapshot())
	}
	if !e2.igeh.collect || !e2.igeh.track {
		t.Fatalf("ige collect=%v track=%v, want true/true", e2.igeh.collect, e2.igeh.track)
	}
	if e2.queue.owner != e2 {
		t.Fatal("queue owner was not relinked")
	}
	if e2.garbage.board != e2.board {
		t.Fatal("garbage board was not relinked")
	}
	if e2.garbage.stalePieces != &e2.zenith.stalePieces {
		t.Fatal("garbage stale counter was not relinked")
	}
	for i := 0; i < 10; i++ {
		e.Tick(nil)
		e2.Tick(nil)
		if !reflect.DeepEqual(e.Snapshot(), e2.Snapshot()) {
			t.Fatalf("state diverged after tick %d", i)
		}
	}
}

func TestRestoreRejectsBadState(t *testing.T) {
	s := New(testConfig()).Snapshot()
	s.Queue.RNG.Value = 0
	if _, err := Restore(s); err == nil {
		t.Fatal("expected rng validation error")
	}
	s = New(testConfig()).Snapshot()
	s.Board.Width++
	if _, err := Restore(s); err == nil {
		t.Fatal("expected board validation error")
	}
}
