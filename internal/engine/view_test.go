package engine

import "testing"

func TestViewIsDetached(t *testing.T) {
	e := New(Config{Seed: 3})
	e.Tick([]Input{{Type: "keydown", Key: KeyHardDrop}})
	v := e.View()
	if len(v.Board) != 20 || len(v.Board[0]) != 10 {
		t.Fatalf("board %dx%d", len(v.Board), len(v.Board[0]))
	}
	if v.Falling == nil {
		t.Fatal("no falling piece")
	}
	v.Board[0][0] = Mino("X")
	v.Queue[0] = Mino("Y")
	v.Falling.X = 99
	v.Falling.Cells[0].X = 99
	v.Stats.Pieces = 999

	after := e.View()
	if after.Board[0][0] == Mino("X") {
		t.Fatal("board aliases engine state")
	}
	if after.Queue[0] == Mino("Y") {
		t.Fatal("queue aliases engine state")
	}
	if after.Falling.X == 99 {
		t.Fatal("falling aliases engine state")
	}
	if after.Falling.Cells[0].X == 99 {
		t.Fatal("falling cells alias engine state")
	}
	if after.Stats.Pieces == 999 {
		t.Fatal("stats aliases engine state")
	}
}

func TestViewPieceCellsMatchAbsoluteCoordinates(t *testing.T) {
	e := New(Config{Seed: 3, Width: 10, Height: 20, Buffer: 20})
	e.Tick(nil)
	v := e.View()
	if v.Falling == nil {
		t.Fatal("no falling piece")
	}
	want := e.falling.absolute()
	if len(v.Falling.Cells) != len(want) {
		t.Fatalf("cells = %d, want %d", len(v.Falling.Cells), len(want))
	}
	for i, c := range want {
		if v.Falling.Cells[i] != (Cell{X: c[0], Y: c[1]}) {
			t.Fatalf("cell %d = %+v, want %d,%d", i, v.Falling.Cells[i], c[0], c[1])
		}
	}
}

func TestKeyQueueAcceptsKeys(t *testing.T) {
	var q KeyQueue
	q.Down(KeyLeft)
	q.UpAt(KeyRight, 0.5)
	q.DownAt(KeyRotateCW, 0)
	if q.Err() != nil {
		t.Fatal(q.Err())
	}
	if q.Len() != 3 {
		t.Fatalf("len = %d", q.Len())
	}
	in := q.Drain()
	if len(in) != 3 {
		t.Fatalf("drained %d", len(in))
	}
	if in[0].Type != "keydown" || in[0].Key != KeyLeft {
		t.Fatalf("first = %+v", in[0])
	}
	if in[1].Type != "keyup" || in[1].Subframe != 0.5 {
		t.Fatalf("second = %+v", in[1])
	}
	if q.Len() != 0 || q.Err() != nil {
		t.Fatalf("drain did not reset: len=%d err=%v", q.Len(), q.Err())
	}
}

func TestKeyQueueRejects(t *testing.T) {
	var q KeyQueue
	q.Down("fly")
	if q.Err() == nil {
		t.Fatal("unknown key accepted")
	}
	if q.Len() != 0 {
		t.Fatalf("rejected key queued: %d", q.Len())
	}
	var q2 KeyQueue
	q2.DownAt(KeyHold, 1)
	if q2.Err() == nil {
		t.Fatal("subframe 1 accepted")
	}
	var q3 KeyQueue
	q3.UpAt(KeyHold, -0.1)
	if q3.Err() == nil {
		t.Fatal("negative subframe accepted")
	}
	q3.Reset()
	if q3.Err() != nil || q3.Len() != 0 {
		t.Fatal("reset did not clear the error")
	}
}
