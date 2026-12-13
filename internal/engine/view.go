package engine

type View struct {
	Frame       int               `json:"frame"`
	Board       [][]Mino          `json:"board"`
	Falling     *PieceView        `json:"falling,omitempty"`
	Queue       []Mino            `json:"queue"`
	Hold        Mino              `json:"hold"`
	HasHold     bool              `json:"has_hold"`
	HoldLocked  bool              `json:"hold_locked"`
	Incoming    []IncomingGarbage `json:"incoming"`
	Stats       Stats             `json:"stats"`
	Dead        bool              `json:"dead"`
	DeathReason string            `json:"death_reason"`
}

type PieceView struct {
	Mino     Mino    `json:"mino"`
	X        int     `json:"x"`
	Y        float64 `json:"y"`
	Rotation int     `json:"rotation"`
	Locking  float64 `json:"locking"`
	SafeLock int     `json:"safe_lock"`
}

type IncomingGarbage struct {
	Amount int   `json:"amount"`
	Size   int   `json:"size"`
	GameID int64 `json:"game_id"`
	At     int64 `json:"at"`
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
