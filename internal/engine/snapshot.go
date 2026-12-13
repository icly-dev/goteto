package engine

import "fmt"

// Snapshot is a complete, serializable engine state. It is used by tests and by
// checkpoint seeking: restore a snapshot, or compare hashes after a round trip.
type Snapshot struct {
	Config Config `json:"config"`

	Board   BoardSnapshot  `json:"board"`
	Queue   QueueSnapshot  `json:"queue"`
	Falling *PieceSnapshot `json:"falling"`

	Held       Mino `json:"held"`
	HasHeld    bool `json:"has_held"`
	HoldLocked bool `json:"hold_locked"`
	IHSFlag    bool `json:"ihs_flag"`

	Frame    int     `json:"frame"`
	Subframe float64 `json:"subframe"`
	Flags    uint32  `json:"flags"`

	Gravity           TrackerSnapshot `json:"gravity"`
	GarbageCap        TrackerSnapshot `json:"garbage_cap"`
	GarbageMultiplier TrackerSnapshot `json:"garbage_multiplier"`

	Garbage GarbageSnapshot `json:"garbage"`
	IGE     IGESnapshot     `json:"ige"`
	Input   InputSnapshot   `json:"input"`

	Stats            Stats           `json:"stats"`
	LastSpin         SpinType        `json:"last_spin"`
	LastWasClear     bool            `json:"last_was_clear"`
	LastWasAttack    bool            `json:"last_was_attack"`
	LastClearCount   int             `json:"last_clear_count"`
	LastClearPiece   Mino            `json:"last_clear_piece"`
	LastClearSpin    string          `json:"last_clear_spin"`
	LastClearWasDupe bool            `json:"last_clear_was_dupe"`
	Wounds           []WoundSnapshot `json:"wounds,omitempty"`
	DeathReason      string          `json:"death_reason"`
	PCB2B            int             `json:"pc_b2b"`
	B2BAt            int             `json:"b2b_at"`

	LastLockX    int  `json:"last_lock_x"`
	LastLockY    int  `json:"last_lock_y"`
	TankPending  bool `json:"tank_pending"`
	CancelStreak int  `json:"cancel_streak"`

	Stock       int   `json:"stock"`
	Paused      bool  `json:"paused"`
	DuoPause    bool  `json:"duo_pause"`
	PauseFrames int   `json:"pause_frames"`
	SpawnDelay  int   `json:"spawn_delay"`
	AreIssued   int64 `json:"are_issued"`
	IRSPending  int   `json:"irs_pending"`
	IHSPending  bool  `json:"ihs_pending"`
	InSubframe  bool  `json:"in_subframe"`
	NoMove      bool  `json:"no_move"`

	Zenith ZenithSnapshot `json:"zenith"`

	Dead      bool    `json:"dead"`
	DeadFrame int     `json:"dead_frame"`
	Glock     float64 `json:"glock"`

	Entry GarbageEntrySnapshot `json:"garbage_entry"`
}

type PendingGarbageSnapshot struct {
	Due    int64 `json:"due"`
	Size   int   `json:"size"`
	Column int   `json:"column"`
	Holes  []int `json:"holes,omitempty"`
}

type WoundSnapshot struct {
	X   int `json:"x"`
	Y   int `json:"y"`
	Amt int `json:"amt"`
}

type GarbageEntrySnapshot struct {
	ARE          int                      `json:"are"`
	AREBump      int                      `json:"are_bump"`
	LockedUntil  int64                    `json:"locked_until"`
	LastReceived int                      `json:"last_received"`
	Delayed      []PendingGarbageSnapshot `json:"delayed"`
	AREQueue     []PendingGarbageSnapshot `json:"are_queue"`
}

type BoardSnapshot struct {
	Width  int      `json:"width"`
	Height int      `json:"height"`
	Buffer int      `json:"buffer"`
	Rows   [][]Mino `json:"rows"`
}

type RNGSnapshot struct {
	Value int64 `json:"value"`
	Index int   `json:"index"`
}

type QueueSnapshot struct {
	RNG           RNGSnapshot `json:"rng"`
	Pieces        []Mino      `json:"pieces"`
	MinLen        int         `json:"min_len"`
	BagType       string      `json:"bag_type,omitempty"`
	LastGenerated int         `json:"last_generated,omitempty"`
	BagID         int         `json:"bag_id,omitempty"`
	BagEx         []Mino      `json:"bag_ex,omitempty"`
	SeenI5        bool        `json:"seen_i5,omitempty"`
	NoSZO         bool        `json:"no_szo,omitempty"`
}

type PieceSnapshot struct {
	Symbol   Mino    `json:"symbol"`
	X        int     `json:"x"`
	Y        float64 `json:"y"`
	Rotation int     `json:"rotation"`

	Locking        float64 `json:"locking"`
	LockResets     int     `json:"lock_resets"`
	RotResets      int     `json:"rot_resets"`
	SafeLock       int     `json:"safe_lock"`
	HighestY       int     `json:"highest_y"`
	IRS            int     `json:"irs"`
	IHS            bool    `json:"ihs"`
	TotalRotations int     `json:"total_rotations"`
	Keys           int     `json:"keys"`
}

type TrackerSnapshot struct {
	Value    float64 `json:"value"`
	Increase float64 `json:"increase"`
	Margin   float64 `json:"margin"`
	Frame    int     `json:"frame"`
}

type IncomingGarbageSnapshot struct {
	Amount     int   `json:"amount"`
	Size       int   `json:"size"`
	CID        int   `json:"cid"`
	GameID     int64 `json:"game_id"`
	Phase      int   `json:"phase"`
	Queued     bool  `json:"queued"`
	Active     bool  `json:"active"`
	Status     int   `json:"status"`
	FirstCycle bool  `json:"first_cycle"`
	At         int64 `json:"at"`
	Issued     int64 `json:"issued"`
	Scheduled  bool  `json:"scheduled"`
	Arrival    bool  `json:"arrival"`
	Column     int   `json:"column"`
	HasColumn  bool  `json:"has_column"`
}

type GarbageSnapshot struct {
	Queue            []IncomingGarbageSnapshot  `json:"queue"`
	Hesitated        []IncomingGarbageSnapshot  `json:"hesitated,omitempty"`
	RNG              RNGSnapshot                `json:"rng"`
	LastTankTime     int64                      `json:"last_tank_time"`
	LastColumn       int                        `json:"last_column"`
	HasLastColumn    bool                       `json:"has_last_column"`
	HasChangedColumn bool                       `json:"has_changed_column"`
	Ahead            []int                      `json:"ahead,omitempty"`
	Sent             int                        `json:"sent"`
	Phase            int                        `json:"phase"`
	Favor            int                        `json:"favor,omitempty"`
	Grace            int                        `json:"grace,omitempty"`
	GraceStillMessy  bool                       `json:"grace_still_messy,omitempty"`
	Altitude         float64                    `json:"altitude,omitempty"`
	WindupUntil      int64                      `json:"windup_until,omitempty"`
	Exploding        []ScheduledGarbageSnapshot `json:"exploding,omitempty"`
}

type ScheduledGarbageSnapshot struct {
	At   int64                   `json:"at"`
	Item IncomingGarbageSnapshot `json:"item"`
}

type IGERecordSnapshot struct {
	IID    int `json:"iid"`
	Amount int `json:"amount"`
}

type IGEPlayerSnapshot struct {
	Incoming int                 `json:"incoming"`
	Outgoing []IGERecordSnapshot `json:"outgoing"`
}

type IGESnapshot struct {
	IID     int                          `json:"iid"`
	Targets []int64                      `json:"targets"`
	Players map[string]IGEPlayerSnapshot `json:"players"`
	Sent    []AttackSnapshot             `json:"sent,omitempty"`
	OriginX int                          `json:"origin_x"`
	OriginY int                          `json:"origin_y"`
}

type AttackSnapshot struct {
	Target int64 `json:"target"`
	IID    int   `json:"iid"`
	AckIID int   `json:"ack_iid"`
	Amount int   `json:"amount"`
	X      int   `json:"x"`
	Y      int   `json:"y"`
}

type ZenithSnapshot struct {
	Rank              float64                `json:"rank"`
	ClimbPts          float64                `json:"climb_pts"`
	Altitude          float64                `json:"altitude"`
	PeakRank          float64                `json:"peak_rank"`
	MaxRank           float64                `json:"max_rank"`
	RankLockedUntil   int64                  `json:"rank_locked_until"`
	PromotionFatigue  int                    `json:"promotion_fatigue"`
	LastPromote       bool                   `json:"last_promote"`
	BonusRemaining    float64                `json:"bonus_remaining"`
	TargetingGrace    int                    `json:"targeting_grace"`
	Floor             int                    `json:"floor"`
	LastCancel        int64                  `json:"last_cancel"`
	LastAttackTime    int64                  `json:"last_attack_time"`
	MaxMessy          bool                   `json:"max_messy"`
	Blighted          bool                   `json:"blighted"`
	LastFloorChange   int64                  `json:"last_floor_change"`
	ReceiveMultiplier float64                `json:"receive_multiplier"`
	StaleTime         int64                  `json:"stale_time"`
	StalePieces       int                    `json:"stale_pieces"`
	QuadCols          []int                  `json:"quad_cols,omitempty"`
	LJCols            []int                  `json:"lj_cols,omitempty"`
	SZCols            []int                  `json:"sz_cols,omitempty"`
	SZSick            []Mino                 `json:"sz_sick,omitempty"`
	AllyIncapacitated bool                   `json:"ally_incapacitated"`
	Incapacitated     bool                   `json:"incapacitated"`
	AloneSince        int64                  `json:"alone_since"`
	ReviveLevel       int                    `json:"revive_level"`
	Revives           int                    `json:"revives"`
	RevivesTotal      int                    `json:"revives_total"`
	RevivesMaxOfBoth  int                    `json:"revives_max_of_both"`
	RevivePrompts     []RevivePromptSnapshot `json:"revive_prompts,omitempty"`
	PromptStartTime   int64                  `json:"prompt_start_time"`
	HighestRevive     float64                `json:"highest_revive"`
	QuadBuckets       []int                  `json:"quad_buckets,omitempty"`
	SpinBuckets       []string               `json:"spin_buckets,omitempty"`
	ReviveOtherAt     int64                  `json:"revive_other_at"`
	ReviveSelfAt      int64                  `json:"revive_self_at"`
	LastPieceTime     int64                  `json:"last_piece_time"`
	Top3RowsSince     int64                  `json:"top3_rows_since"`
	HasTop3RowsSince  bool                   `json:"has_top3_rows_since"`
	NoGarbageSince    int64                  `json:"no_garbage_since"`
	HasNoGarbageSince bool                   `json:"has_no_garbage_since"`
	NoRevive          bool                   `json:"no_revive"`
	BonusFromAlly     float64                `json:"bonus_from_ally"`
	TotalBonus        float64                `json:"total_bonus"`
	LastDoublePiece   Mino                   `json:"last_double_piece"`
}

type RevivePromptSnapshot struct {
	ID        string `json:"id"`
	Rank      string `json:"rank"`
	Label     string `json:"label"`
	LabelType int    `json:"label_type"`
	Count     int    `json:"count"`
	Target    int    `json:"target"`
	Complete  bool   `json:"complete"`
	Locked    bool   `json:"locked"`
	Stunned   bool   `json:"stunned"`
}

type InputSnapshot struct {
	LHeld bool `json:"l_held"`
	RHeld bool `json:"r_held"`

	LDAS float64 `json:"l_das"`
	RDAS float64 `json:"r_das"`
	LARR float64 `json:"l_arr"`
	RARR float64 `json:"r_arr"`

	LastShift int `json:"last_shift"`

	SoftDrop  bool `json:"soft_drop"`
	Hold      bool `json:"hold"`
	RotateCW  bool `json:"rotate_cw"`
	RotateCCW bool `json:"rotate_ccw"`
	Rotate180 bool `json:"rotate_180"`
}

// Snapshot returns a deep copy of the engine state. The engine is not mutated.
func (e *Engine) Snapshot() Snapshot {
	s := Snapshot{
		Config: e.cfg,
		Board: BoardSnapshot{
			Width:  e.board.width,
			Height: e.board.height,
			Buffer: e.board.buffer,
			Rows:   make([][]Mino, len(e.board.state)),
		},
		Queue: QueueSnapshot{
			RNG:           RNGSnapshot{Value: e.queue.rng.value, Index: e.queue.rng.index},
			Pieces:        append([]Mino(nil), e.queue.pieces...),
			MinLen:        e.queue.minLen,
			BagType:       e.queue.bagType,
			LastGenerated: e.queue.lastGenerated,
			BagID:         e.queue.bagID,
			BagEx:         append([]Mino(nil), e.queue.bagEx...),
			SeenI5:        e.queue.seenI5,
			NoSZO:         e.queue.noSZO,
		},
		Held:       e.held,
		HasHeld:    e.hasHeld,
		HoldLocked: e.holdLocked,
		IHSFlag:    e.ihsFlag,
		Frame:      e.frame,
		Subframe:   e.subframe,
		Flags:      e.flags,
		Gravity:    TrackerSnapshot{Value: e.gravity.value, Increase: e.gravity.increase, Margin: e.gravity.margin, Frame: e.gravity.frame},
		GarbageCap: TrackerSnapshot{Value: e.garbageCap.value, Increase: e.garbageCap.increase, Margin: e.garbageCap.margin, Frame: e.garbageCap.frame},
		GarbageMultiplier: TrackerSnapshot{
			Value: e.garbageMultiplier.value, Increase: e.garbageMultiplier.increase, Margin: e.garbageMultiplier.margin, Frame: e.garbageMultiplier.frame,
		},
		IGE: IGESnapshot{
			IID:     e.igeh.iid,
			Targets: append([]int64(nil), e.igeh.targets...),
			Players: make(map[string]IGEPlayerSnapshot, len(e.igeh.players)),
			Sent:    attackSnapshots(e.igeh.sent),
			OriginX: e.igeh.originX,
			OriginY: e.igeh.originY,
		},
		Input: InputSnapshot{
			LHeld: e.input.lHeld, RHeld: e.input.rHeld,
			LDAS: e.input.lDAS, RDAS: e.input.rDAS,
			LARR: e.input.lARR, RARR: e.input.rARR,
			LastShift: e.input.lastShift,
			SoftDrop:  e.input.keys.softDrop,
			Hold:      e.input.keys.hold,
			RotateCW:  e.input.keys.rotateCW,
			RotateCCW: e.input.keys.rotateCCW,
			Rotate180: e.input.keys.rotate180,
		},
		Stats:            e.stats,
		LastSpin:         e.lastSpin,
		LastWasClear:     e.lastWasClear,
		LastWasAttack:    e.lastWasAttack,
		LastClearCount:   e.lastClearCount,
		LastClearPiece:   e.lastClearPiece,
		LastClearSpin:    e.lastClearSpin,
		LastClearWasDupe: e.lastClearWasDupe,
		DeathReason:      e.deathReason,
		PCB2B:            e.pcB2B,
		B2BAt:            e.b2bAt,
		LastLockX:        e.lastLockX,
		LastLockY:        e.lastLockY,
		TankPending:      e.tankPending,
		CancelStreak:     e.cancelStreak,
		Stock:            e.stock,
		Paused:           e.paused,
		DuoPause:         e.duoPause,
		PauseFrames:      e.pauseFrames,
		SpawnDelay:       e.spawnDelay,
		AreIssued:        e.areIssued,
		IRSPending:       e.irsPending,
		IHSPending:       e.ihsPending,
		InSubframe:       e.inSubframe,
		NoMove:           e.noMove,
		Zenith:           zenithSnapshot(e.zenith),
		Dead:             e.dead,
		DeadFrame:        e.deadFrame,
		Glock:            e.glock,
		Entry: GarbageEntrySnapshot{
			ARE:          e.garbageARE,
			AREBump:      e.garbageAREBump,
			LockedUntil:  e.areLockedUntil,
			LastReceived: e.lastReceivedCount,
			Delayed:      pendingSnapshots(e.delayedLines),
			AREQueue:     pendingSnapshots(e.areLines),
		},
	}
	for y := range e.board.state {
		row := make([]Mino, e.board.width)
		for x, t := range e.board.state[y] {
			if t != nil {
				row[x] = t.mino
			}
		}
		s.Board.Rows[y] = row
	}
	for _, w := range e.wounds {
		x, y, ok := findTile(e.board, w.hole)
		if !ok {
			continue
		}
		s.Wounds = append(s.Wounds, WoundSnapshot{X: x, Y: y, Amt: w.amt})
	}
	if e.falling != nil {
		f := e.falling
		s.Falling = &PieceSnapshot{
			Symbol: f.symbol, X: f.x, Y: f.y, Rotation: f.rotation,
			Locking: f.locking, LockResets: f.lockResets, RotResets: f.rotResets,
			SafeLock: f.safeLock, HighestY: f.highestY, IRS: f.irs, IHS: f.ihs,
			TotalRotations: f.totalRotations, Keys: f.keys,
		}
	}
	s.Garbage.Queue = incomingSnapshots(e.garbage.queue)
	s.Garbage.Hesitated = incomingSnapshots(e.garbage.hesitated)
	s.Garbage.RNG = RNGSnapshot{Value: e.garbage.rng.value, Index: e.garbage.rng.index}
	s.Garbage.LastTankTime = e.garbage.lastTankTime
	s.Garbage.LastColumn = e.garbage.lastColumn
	s.Garbage.HasLastColumn = e.garbage.hasLastColumn
	s.Garbage.HasChangedColumn = e.garbage.hasChangedColumn
	s.Garbage.Ahead = append([]int(nil), e.garbage.ahead...)
	s.Garbage.Sent = e.garbage.sent
	s.Garbage.Phase = e.garbage.phase
	s.Garbage.Favor = e.garbage.favor
	s.Garbage.Grace = e.garbage.grace
	s.Garbage.GraceStillMessy = e.garbage.gracestillmessy
	s.Garbage.Altitude = e.garbage.altitude
	s.Garbage.WindupUntil = e.garbage.windupUntil
	s.Garbage.Exploding = scheduledSnapshots(e.garbage.exploding)
	for id, p := range e.igeh.players {
		ps := IGEPlayerSnapshot{Incoming: p.incoming}
		for _, rec := range p.outgoing {
			ps.Outgoing = append(ps.Outgoing, IGERecordSnapshot{IID: rec.iid, Amount: rec.amount})
		}
		s.IGE.Players[fmt.Sprintf("%d", id)] = ps
	}
	return s
}

// Restore rebuilds an engine from a snapshot. It rejects inconsistent state
// instead of guessing.
func Restore(s Snapshot) (*Engine, error) {
	e := New(s.Config)
	if s.Board.Width != e.board.width || s.Board.Height != e.board.height || s.Board.Buffer != e.board.buffer {
		return nil, fmt.Errorf("snapshot: board %dx%d+%d does not match config %dx%d+%d",
			s.Board.Width, s.Board.Height, s.Board.Buffer, e.board.width, e.board.height, e.board.buffer)
	}
	if len(s.Board.Rows) != e.board.fullHeight() {
		return nil, fmt.Errorf("snapshot: %d board rows, want %d", len(s.Board.Rows), e.board.fullHeight())
	}
	state := make([][]*tile, len(s.Board.Rows))
	for y, row := range s.Board.Rows {
		if len(row) != s.Board.Width {
			return nil, fmt.Errorf("snapshot: row %d has %d cells, want %d", y, len(row), s.Board.Width)
		}
		cells := make([]*tile, len(row))
		for x, m := range row {
			if m == "" {
				continue
			}
			if m != MinoGarbage && m != MinoBomb {
				if _, ok := shapeDataFor(m); !ok {
					return nil, fmt.Errorf("snapshot: row %d cell %d: unknown mino %q", y, x, m)
				}
			}
			cells[x] = &tile{mino: m}
		}
		state[y] = cells
	}
	e.board.state = state

	if s.Queue.RNG.Value <= 0 || s.Queue.RNG.Value >= rngModulus {
		return nil, fmt.Errorf("snapshot: queue rng out of range: %d", s.Queue.RNG.Value)
	}
	if s.Queue.MinLen <= 0 {
		return nil, fmt.Errorf("snapshot: queue min_len = %d", s.Queue.MinLen)
	}
	for _, m := range s.Queue.Pieces {
		if _, ok := shapeDataFor(m); !ok {
			return nil, fmt.Errorf("snapshot: queue contains unknown mino %q", m)
		}
	}
	e.queue = &queue{
		rng:           &rng{value: s.Queue.RNG.Value, index: s.Queue.RNG.Index},
		pieces:        append([]Mino(nil), s.Queue.Pieces...),
		minLen:        s.Queue.MinLen,
		bagType:       s.Queue.BagType,
		lastGenerated: s.Queue.LastGenerated,
		bagID:         s.Queue.BagID,
		bagEx:         append([]Mino(nil), s.Queue.BagEx...),
		seenI5:        s.Queue.SeenI5,
		noSZO:         s.Queue.NoSZO,
		owner:         e,
	}

	if s.Falling == nil {
		e.falling = nil
	} else {
		shape, ok := shapeDataFor(s.Falling.Symbol)
		if !ok {
			return nil, fmt.Errorf("snapshot: falling piece has unknown mino %q", s.Falling.Symbol)
		}
		e.falling = &piece{
			symbol: s.Falling.Symbol, shape: shape,
			x: s.Falling.X, y: s.Falling.Y, rotation: s.Falling.Rotation,
			locking: s.Falling.Locking, lockResets: s.Falling.LockResets,
			rotResets: s.Falling.RotResets, safeLock: s.Falling.SafeLock,
			highestY: s.Falling.HighestY, irs: s.Falling.IRS, ihs: s.Falling.IHS,
			totalRotations: s.Falling.TotalRotations, keys: s.Falling.Keys,
		}
	}

	if s.Garbage.RNG.Value <= 0 || s.Garbage.RNG.Value >= rngModulus {
		return nil, fmt.Errorf("snapshot: garbage rng out of range: %d", s.Garbage.RNG.Value)
	}
	e.garbage = newGarbageQueue(garbageConfigFor(e.cfg))
	e.garbage.board = e.board
	e.garbage.rng = &rng{value: s.Garbage.RNG.Value, index: s.Garbage.RNG.Index}
	e.garbage.lastTankTime = s.Garbage.LastTankTime
	e.garbage.lastColumn = s.Garbage.LastColumn
	e.garbage.hasLastColumn = s.Garbage.HasLastColumn
	e.garbage.hasChangedColumn = s.Garbage.HasChangedColumn
	e.garbage.ahead = append([]int(nil), s.Garbage.Ahead...)
	e.garbage.sent = s.Garbage.Sent
	e.garbage.phase = s.Garbage.Phase
	e.garbage.favor = s.Garbage.Favor
	e.garbage.grace = s.Garbage.Grace
	e.garbage.gracestillmessy = s.Garbage.GraceStillMessy
	e.garbage.altitude = s.Garbage.Altitude
	e.garbage.windupUntil = s.Garbage.WindupUntil
	e.garbage.queue = restoreIncoming(s.Garbage.Queue)
	e.garbage.hesitated = restoreIncoming(s.Garbage.Hesitated)
	e.garbage.exploding = restoreScheduled(s.Garbage.Exploding)

	e.igeh = &igeHandler{
		iid:     s.IGE.IID,
		targets: append([]int64(nil), s.IGE.Targets...),
		players: make(map[int64]*igePlayer, len(s.IGE.Players)),
		originX: s.IGE.OriginX,
		originY: s.IGE.OriginY,
	}
	for _, a := range s.IGE.Sent {
		e.igeh.sent = append(e.igeh.sent, Attack{Target: a.Target, IID: a.IID, AckIID: a.AckIID, Amount: a.Amount, X: a.X, Y: a.Y})
	}
	e.igeh.collect = e.cfg.CollectAttacks
	e.igeh.track = e.acksGarbage()
	for key, ps := range s.IGE.Players {
		var id int64
		if _, err := fmt.Sscanf(key, "%d", &id); err != nil {
			return nil, fmt.Errorf("snapshot: bad ige player id %q: %w", key, err)
		}
		p := &igePlayer{incoming: ps.Incoming}
		for _, rec := range ps.Outgoing {
			p.outgoing = append(p.outgoing, igeRecord{iid: rec.IID, amount: rec.Amount})
		}
		e.igeh.players[id] = p
	}

	e.held = s.Held
	e.hasHeld = s.HasHeld
	e.holdLocked = s.HoldLocked
	e.ihsFlag = s.IHSFlag
	e.frame = s.Frame
	e.subframe = s.Subframe
	e.flags = s.Flags
	e.gravity = increaseTracker{value: s.Gravity.Value, increase: s.Gravity.Increase, margin: s.Gravity.Margin, frame: s.Gravity.Frame}
	e.garbageCap = increaseTracker{value: s.GarbageCap.Value, increase: s.GarbageCap.Increase, margin: s.GarbageCap.Margin, frame: s.GarbageCap.Frame}
	e.garbageMultiplier = increaseTracker{value: s.GarbageMultiplier.Value, increase: s.GarbageMultiplier.Increase, margin: s.GarbageMultiplier.Margin, frame: s.GarbageMultiplier.Frame}
	e.input = struct {
		lHeld, rHeld bool
		lDAS, rDAS   float64
		lARR, rARR   float64
		lastShift    int
		keys         inputKeys
	}{
		lHeld: s.Input.LHeld, rHeld: s.Input.RHeld,
		lDAS: s.Input.LDAS, rDAS: s.Input.RDAS,
		lARR: s.Input.LARR, rARR: s.Input.RARR,
		lastShift: s.Input.LastShift,
		keys: inputKeys{
			softDrop: s.Input.SoftDrop, hold: s.Input.Hold,
			rotateCW: s.Input.RotateCW, rotateCCW: s.Input.RotateCCW, rotate180: s.Input.Rotate180,
		},
	}
	e.stats = s.Stats
	e.lastSpin = s.LastSpin
	e.lastWasClear = s.LastWasClear
	e.lastWasAttack = s.LastWasAttack
	e.deathReason = s.DeathReason
	e.pcB2B = s.PCB2B
	e.b2bAt = s.B2BAt
	e.lastLockX = s.LastLockX
	e.lastLockY = s.LastLockY
	e.tankPending = s.TankPending
	e.cancelStreak = s.CancelStreak
	e.stock = s.Stock
	e.paused = s.Paused
	e.duoPause = s.DuoPause
	e.pauseFrames = s.PauseFrames
	e.spawnDelay = s.SpawnDelay
	e.areIssued = s.AreIssued
	e.irsPending = s.IRSPending
	e.ihsPending = s.IHSPending
	e.inSubframe = s.InSubframe
	e.noMove = s.NoMove
	e.zenith = restoreZenith(s.Zenith)
	e.garbage.stalePieces = &e.zenith.stalePieces
	e.dead = s.Dead
	e.deadFrame = s.DeadFrame
	e.glock = s.Glock
	e.garbageARE = s.Entry.ARE
	e.garbageAREBump = s.Entry.AREBump
	e.areLockedUntil = s.Entry.LockedUntil
	e.lastReceivedCount = s.Entry.LastReceived
	e.delayedLines = restorePending(s.Entry.Delayed)
	e.areLines = restorePending(s.Entry.AREQueue)
	e.lastClearCount = s.LastClearCount
	e.lastClearPiece = s.LastClearPiece
	e.lastClearSpin = s.LastClearSpin
	e.lastClearWasDupe = s.LastClearWasDupe
	for i, w := range s.Wounds {
		if w.X < 0 || w.X >= e.board.width || w.Y < 0 || w.Y >= e.board.fullHeight() {
			return nil, fmt.Errorf("snapshot: wound %d at %d,%d is outside the board", i, w.X, w.Y)
		}
		hole := e.board.state[w.Y][w.X]
		if hole == nil {
			return nil, fmt.Errorf("snapshot: wound %d at %d,%d has no tile", i, w.X, w.Y)
		}
		e.wounds = append(e.wounds, woundTimer{hole: hole, amt: w.Amt})
	}
	return e, nil
}

func incomingSnapshots(items []incomingGarbage) []IncomingGarbageSnapshot {
	if len(items) == 0 {
		return nil
	}
	out := make([]IncomingGarbageSnapshot, len(items))
	for i, item := range items {
		out[i] = incomingSnapshot(item)
	}
	return out
}

func incomingSnapshot(item incomingGarbage) IncomingGarbageSnapshot {
	return IncomingGarbageSnapshot{
		Amount: item.amount, Size: item.size, CID: item.cid, GameID: item.gameid,
		Phase: item.phase, Queued: item.queued, Active: item.active,
		Status: int(item.status), FirstCycle: item.firstCycle,
		At: item.at, Issued: item.issued,
		Scheduled: item.scheduled, Arrival: item.arrival,
		Column: item.column, HasColumn: item.hasColumn,
	}
}

func restoreIncoming(items []IncomingGarbageSnapshot) []incomingGarbage {
	if len(items) == 0 {
		return nil
	}
	out := make([]incomingGarbage, len(items))
	for i, item := range items {
		out[i] = incomingGarbage{
			amount: item.Amount, size: item.Size, cid: item.CID, gameid: item.GameID,
			phase: item.Phase, queued: item.Queued, active: item.Active,
			status: garbageStatus(item.Status), firstCycle: item.FirstCycle,
			at: item.At, issued: item.Issued,
			scheduled: item.Scheduled, arrival: item.Arrival,
			column: item.Column, hasColumn: item.HasColumn,
		}
	}
	return out
}

func scheduledSnapshots(items []scheduledGarbage) []ScheduledGarbageSnapshot {
	if len(items) == 0 {
		return nil
	}
	out := make([]ScheduledGarbageSnapshot, len(items))
	for i, item := range items {
		out[i] = ScheduledGarbageSnapshot{At: item.at, Item: incomingSnapshot(item.item)}
	}
	return out
}

func restoreScheduled(items []ScheduledGarbageSnapshot) []scheduledGarbage {
	if len(items) == 0 {
		return nil
	}
	out := make([]scheduledGarbage, len(items))
	for i, item := range items {
		out[i] = scheduledGarbage{at: item.At, item: restoreIncoming([]IncomingGarbageSnapshot{item.Item})[0]}
	}
	return out
}

func attackSnapshots(items []Attack) []AttackSnapshot {
	if len(items) == 0 {
		return nil
	}
	out := make([]AttackSnapshot, len(items))
	for i, item := range items {
		out[i] = AttackSnapshot{Target: item.Target, IID: item.IID, AckIID: item.AckIID, Amount: item.Amount, X: item.X, Y: item.Y}
	}
	return out
}

func zenithSnapshot(z zenithState) ZenithSnapshot {
	s := ZenithSnapshot{
		Rank: z.rank, ClimbPts: z.climbPts, Altitude: z.altitude,
		PeakRank: z.peakRank, MaxRank: z.maxRank,
		RankLockedUntil: z.rankLockedUntil, PromotionFatigue: z.promotionFatigue,
		LastPromote: z.lastPromote, BonusRemaining: z.bonusRemaining,
		TargetingGrace: z.targetingGrace, Floor: z.floor,
		LastCancel: z.lastCancel, LastAttackTime: z.lastAttackTime,
		MaxMessy: z.maxMessy, Blighted: z.blighted,
		LastFloorChange: z.lastFloorChange, ReceiveMultiplier: z.receiveMultiplier,
		StaleTime: z.staleTime, StalePieces: z.stalePieces,
		QuadCols:          append([]int(nil), z.quadCols...),
		LJCols:            append([]int(nil), z.ljCols...),
		SZCols:            append([]int(nil), z.szCols...),
		SZSick:            append([]Mino(nil), z.szSick...),
		AllyIncapacitated: z.allyIncapacitated, Incapacitated: z.incapacitated,
		AloneSince: z.aloneSince, ReviveLevel: z.reviveLevel,
		Revives: z.revives, RevivesTotal: z.revivesTotal,
		RevivesMaxOfBoth: z.revivesMaxOfBoth,
		PromptStartTime:  z.promptStartTime, HighestRevive: z.highestRevive,
		QuadBuckets:   append([]int(nil), z.quadBuckets...),
		SpinBuckets:   append([]string(nil), z.spinBuckets...),
		ReviveOtherAt: z.reviveOtherAt, ReviveSelfAt: z.reviveSelfAt,
		LastPieceTime: z.lastPieceTime, Top3RowsSince: z.top3RowsSince,
		HasTop3RowsSince: z.hasTop3RowsSince, NoGarbageSince: z.noGarbageSince,
		HasNoGarbageSince: z.hasNoGarbageSince, NoRevive: z.noRevive,
		BonusFromAlly: z.bonusFromAlly, TotalBonus: z.totalBonus,
		LastDoublePiece: z.lastDoublePiece,
	}
	for _, p := range z.revivePrompts {
		s.RevivePrompts = append(s.RevivePrompts, RevivePromptSnapshot{
			ID: p.id, Rank: p.rank, Label: p.label, LabelType: p.labelType,
			Count: p.count, Target: p.target, Complete: p.complete,
			Locked: p.locked, Stunned: p.stunned,
		})
	}
	return s
}

func restoreZenith(s ZenithSnapshot) zenithState {
	z := zenithState{
		rank: s.Rank, climbPts: s.ClimbPts, altitude: s.Altitude,
		peakRank: s.PeakRank, maxRank: s.MaxRank,
		rankLockedUntil: s.RankLockedUntil, promotionFatigue: s.PromotionFatigue,
		lastPromote: s.LastPromote, bonusRemaining: s.BonusRemaining,
		targetingGrace: s.TargetingGrace, floor: s.Floor,
		lastCancel: s.LastCancel, lastAttackTime: s.LastAttackTime,
		maxMessy: s.MaxMessy, blighted: s.Blighted,
		lastFloorChange: s.LastFloorChange, receiveMultiplier: s.ReceiveMultiplier,
		staleTime: s.StaleTime, stalePieces: s.StalePieces,
		quadCols:          append([]int(nil), s.QuadCols...),
		ljCols:            append([]int(nil), s.LJCols...),
		szCols:            append([]int(nil), s.SZCols...),
		szSick:            append([]Mino(nil), s.SZSick...),
		allyIncapacitated: s.AllyIncapacitated, incapacitated: s.Incapacitated,
		aloneSince: s.AloneSince, reviveLevel: s.ReviveLevel,
		revives: s.Revives, revivesTotal: s.RevivesTotal,
		revivesMaxOfBoth: s.RevivesMaxOfBoth,
		promptStartTime:  s.PromptStartTime, highestRevive: s.HighestRevive,
		quadBuckets:   append([]int(nil), s.QuadBuckets...),
		spinBuckets:   append([]string(nil), s.SpinBuckets...),
		reviveOtherAt: s.ReviveOtherAt, reviveSelfAt: s.ReviveSelfAt,
		lastPieceTime: s.LastPieceTime, top3RowsSince: s.Top3RowsSince,
		hasTop3RowsSince: s.HasTop3RowsSince, noGarbageSince: s.NoGarbageSince,
		hasNoGarbageSince: s.HasNoGarbageSince, noRevive: s.NoRevive,
		bonusFromAlly: s.BonusFromAlly, totalBonus: s.TotalBonus,
		lastDoublePiece: s.LastDoublePiece,
	}
	for _, p := range s.RevivePrompts {
		z.revivePrompts = append(z.revivePrompts, revivePrompt{
			id: p.ID, rank: p.Rank, label: p.Label, labelType: p.LabelType,
			count: p.Count, target: p.Target, complete: p.Complete,
			locked: p.Locked, stunned: p.Stunned,
		})
	}
	return z
}

func findTile(b *board, t *tile) (int, int, bool) {
	for y := range b.state {
		for x, cell := range b.state[y] {
			if cell == t {
				return x, y, true
			}
		}
	}
	return 0, 0, false
}

func pendingSnapshots(lines []pendingGarbageLine) []PendingGarbageSnapshot {
	if len(lines) == 0 {
		return nil
	}
	out := make([]PendingGarbageSnapshot, len(lines))
	for i, l := range lines {
		out[i] = PendingGarbageSnapshot{Due: l.due, Size: l.size, Column: l.column, Holes: append([]int(nil), l.holes...)}
	}
	return out
}

func restorePending(snaps []PendingGarbageSnapshot) []pendingGarbageLine {
	if len(snaps) == 0 {
		return nil
	}
	out := make([]pendingGarbageLine, len(snaps))
	for i, s := range snaps {
		out[i] = pendingGarbageLine{due: s.Due, size: s.Size, column: s.Column, holes: append([]int(nil), s.Holes...)}
	}
	return out
}

// shapeDataFor is shapeOf with an existence check.
func shapeDataFor(m Mino) (shapeData, bool) {
	s, ok := data.Tetrominoes[string(m)]
	return s, ok
}
