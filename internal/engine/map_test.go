package engine

import "testing"

func newMappedEngine(t *testing.T, raw string) *Engine {
	t.Helper()
	return New(Config{Seed: 1, BagType: "7-bag", Width: 10, Height: 20, Buffer: 20, KickSet: "SRS+", LockResets: 15, LockTime: 30, Map: raw})
}

func TestLoadMapWritesTheBottomRows(t *testing.T) {
	e := newMappedEngine(t, "###__###__\n#_#__#_#__\n__________\n")
	garbage := func(y, x int) bool {
		tile := e.board.state[y][x]
		return tile != nil && tile.mino == MinoGarbage
	}
	for _, x := range []int{0, 1, 2, 5, 6, 7} {
		if !garbage(2, x) {
			t.Fatalf("map row 0 column %d is not garbage", x)
		}
	}
	if garbage(2, 3) || garbage(2, 4) {
		t.Fatalf("map holes are not empty")
	}
	if !garbage(1, 0) || garbage(1, 1) || !garbage(1, 5) {
		t.Fatalf("map row 1 does not match the string")
	}
	for x := 0; x < 10; x++ {
		if e.board.state[0][x] != nil {
			t.Fatalf("row above the map is not empty")
		}
	}
}

func TestLoadMapWritesATetrominoAndIgnoresTheQueue(t *testing.T) {
	e := newMappedEngine(t, "z_________?i,j,l")
	tile := e.board.state[0][0]
	if tile == nil || tile.mino != MinoZ {
		t.Fatalf("map cell = %+v, want a Z tile", tile)
	}
	if e.board.state[0][1] != nil {
		t.Fatalf("map hole is not empty")
	}
	plain := newMappedEngine(t, "z_________")
	if len(e.queue.pieces) != len(plain.queue.pieces) {
		t.Fatalf("queue length %d, want %d without the map queue", len(e.queue.pieces), len(plain.queue.pieces))
	}
	for i := range e.queue.pieces {
		if e.queue.pieces[i] != plain.queue.pieces[i] {
			t.Fatalf("queue piece %d = %q, want %q: the map queue must not be pulled in", i, e.queue.pieces[i], plain.queue.pieces[i])
		}
	}
}

func TestLoadMapRejectsAnUnalignedMap(t *testing.T) {
	e := newMappedEngine(t, "###")
	for y := 0; y < e.board.fullHeight(); y++ {
		for x := 0; x < e.board.width; x++ {
			if e.board.state[y][x] != nil {
				t.Fatalf("unaligned map wrote a tile at %d,%d", y, x)
			}
		}
	}
}
