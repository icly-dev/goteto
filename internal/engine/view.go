package engine

type View struct {
	Frame       int
	Board       [][]Mino
	Falling     *PieceView
	Queue       []Mino
	Hold        Mino
	HasHold     bool
	HoldLocked  bool
	Incoming    []IncomingGarbage
	Stats       Stats
	Dead        bool
	DeathReason string
}

type PieceView struct {
	Mino     Mino
	X        int
	Y        float64
	Rotation int
	Locking  float64
	SafeLock int
}

type IncomingGarbage struct {
	Amount int
	Size   int
	GameID int64
	At     int64
}

func (e *Engine) View() View {
	v := View{
		Frame:       e.frame,
		Board:       make([][]Mino, len(e.board.state)),
		Hold:        e.held,
		HasHold:     e.hasHeld,
		HoldLocked:  e.holdLocked,
		Stats:       e.stats,
		Dead:        e.dead,
		DeathReason: e.deathReason,
	}
	for y := range e.board.state {
		row := make([]Mino, e.board.width)
		for x, t := range e.board.state[y] {
			if t != nil {
				row[x] = t.mino
			}
		}
		v.Board[y] = row
	}
	if len(e.queue.pieces) > 0 {
		v.Queue = append([]Mino(nil), e.queue.pieces...)
	}
	if e.falling != nil {
		v.Falling = &PieceView{
			Mino:     e.falling.symbol,
			X:        e.falling.x,
			Y:        e.falling.y,
			Rotation: e.falling.rotation,
			Locking:  e.falling.locking,
			SafeLock: e.falling.safeLock,
		}
	}
	for _, g := range e.garbage.queue {
		v.Incoming = append(v.Incoming, IncomingGarbage{Amount: g.amount, Size: g.size, GameID: g.gameid, At: g.at})
	}
	return v
}
