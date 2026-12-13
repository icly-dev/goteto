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
