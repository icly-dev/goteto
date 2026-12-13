package engine

import (
	"fmt"
	"io"
	"math"
)

// SpinType is the spin classification of the last piece.
type SpinType string

const (
	SpinNone   SpinType = "none"
	SpinMini   SpinType = "mini"
	SpinNormal SpinType = "normal"
)

type Handling struct {
	ARR      float64
	DAS      float64
	DCD      float64
	SDF      float64
	SafeLock bool
	Cancel   bool
	May20G   bool
	IRS      string
	IHS      string
}

type Config struct {
	Seed    int64
	BagType string
	Map     string

	NoSZO            bool
	ZenithVolatile   bool
	ZenithExpert     bool
	ZenithMessy      bool
	ZenithDoublehole bool
	ZenithGravity    bool
	Zenith           bool
	ZenithGrace      []float64

	// ZenithMods is the room's zenith_mods list.
	ZenithMods    []string
	ZenithMod     string
	ZenithAllSpin bool

	Stock         int
	InfiniteStock bool
	UseBombs      bool
	Width         int
	Height        int
	Buffer        int
	KickSet       string

	Handling Handling

	SpinBonuses        string
	ComboTable         string
	GarbageTargetBonus string
	GarbageBlocking    string
	GarbageQueue       bool
	HasGarbage         bool
	B2BChaining        bool
	B2BCharging        bool
	B2BChargeBase      int
	B2BChargeAt        int

	OpenerPhase         int
	GarbageSpeed        int64
	GarbageHoleSize     int
	GarbagePhase        int
	GarbageEntry        string
	GarbageARE          int
	GarbageAREBump      int
	GarbageCap          int
	GarbageCapMax       int
	GarbageAbsoluteCap  int
	GarbageCapIncrease  float64
	GarbageCapMargin    float64
	GarbageSpecialBonus bool
	GarbageAttackCap    int
	// CancelMultiplier scales the attack that can be cancelled against queued garbage.
	CancelMultiplier  float64
	ZenithDuo         bool
	GarbageMultiplier float64
	GarbageIncrease   float64
	GarbageMargin     float64
	GarbageSeed       int64
	GameID            int64
	GarbageRounding   string
	Messiness         Messiness

	AllClear         bool
	AllClearGarbage  int
	AllClearB2B      int
	AllClearB2BSends bool
	AllClearB2BDupes bool
	AllClearCharges  bool
	B2BExtras        bool

	Gravity         float64
	GravityIncrease float64
	GravityMargin   float64

	Version          int
	InfiniteMovement bool
	GravityMay20G    bool

	LockResets   int
	LockTime     float64
	Clutch       bool
	ARE          int
	LineClearARE int

	Allow180      bool
	AllowHardDrop bool
	DisplayHold   bool
	InfiniteHold  bool
	NoLockout     bool
	// TopoutIsClear reports a natural topout as "topout_clear".
	TopoutIsClear bool
	Passthrough   bool
	// PassthroughMode is the client's passthrough option ("zero",
	// "consistent", "none"). Only the first two track garbage acks.
	PassthroughMode string
	// ReceiveMultiplier scales incoming garbage before rounding and the
	// absolute cap; the client default is 1.
	ReceiveMultiplier float64

	Levels           bool
	AbsoluteLines    bool
	MasterLevels     bool
	LevelStatic      bool
	StartLevel       int
	LevelSpeed       float64
	LevelStaticSpeed int
	LevelGBase       float64
	LevelGSpeed      float64

	Opponents      []int64
	CollectAttacks bool

	LegacyGarbage bool
}

type Stats struct {
	Combo            int     `json:"combo"`
	B2B              int     `json:"b2b"`
	Pieces           int     `json:"pieces"`
	Lines            int     `json:"lines"`
	GarbageSent      int     `json:"garbage_sent"`
	GarbageAttack    int     `json:"garbage_attack"`
	GarbageReceive   int     `json:"garbage_receive"`
	GarbageCleared   int     `json:"garbage_cleared"`
	Inputs           int     `json:"inputs"`
	Holds            int     `json:"holds"`
	Score            int     `json:"score"`
	Level            int     `json:"level"`
	LevelLines       int     `json:"level_lines"`
	LevelLinesNeeded int     `json:"level_lines_needed"`
	TopCombo         int     `json:"top_combo"`
	ComboPower       int     `json:"combo_power"`
	TopBtb           int     `json:"top_btb"`
	BtbPower         int     `json:"btb_power"`
	TSpins           int     `json:"tspins"`
	Kills            int     `json:"kills"`
	Clears           Clears  `json:"clears"`
	Finesse          Finesse `json:"finesse"`
}

type Clears struct {
	Singles          int `json:"singles"`
	Doubles          int `json:"doubles"`
	Triples          int `json:"triples"`
	Quads            int `json:"quads"`
	Pentas           int `json:"pentas"`
	RealTSpins       int `json:"real_tspins"`
	Minitspins       int `json:"minitspins"`
	MinitspinSingles int `json:"minitspin_singles"`
	TSpinSingles     int `json:"tspin_singles"`
	MinitspinDoubles int `json:"minitspin_doubles"`
	TSpinDoubles     int `json:"tspin_doubles"`
	MinitspinTriples int `json:"minitspin_triples"`
	TSpinTriples     int `json:"tspin_triples"`
	MinitspinQuads   int `json:"minitspin_quads"`
	TSpinQuads       int `json:"tspin_quads"`
	TSpinPentas      int `json:"tspin_pentas"`
	AllClear         int `json:"all_clear"`
}

type Finesse struct {
	Combo         int `json:"combo"`
	Faults        int `json:"faults"`
	PerfectPieces int `json:"perfect_pieces"`
}

type Input struct {
	Type     string
	Key      string
	Subframe float64
	Hoisted  bool
	IGE      IGEData
}

type IGEData struct {
	ID    int
	Frame int
	Type  string
	Data  IGEInner
}

type IGEInner struct {
	Type           string
	Amount         int     `json:"amt"`
	AmountExact    float64 `json:"-"`
	Size           int
	IID            int
	CID            int
	GameID         int64
	AckIID         int
	Targets        []int64
	ZenithAltitude float64 `json:"zthalt"`
	Killer         int64
	Victim         int64
}

const (
	flagRotationLeft    = 1 << 0
	flagRotationRight   = 1 << 1
	flagRotation180     = 1 << 2
	flagRotationSpin    = 1 << 3
	flagRotationMini    = 1 << 4
	flagRotationAll     = flagRotationLeft | flagRotationRight | flagRotation180 | flagRotationSpin | flagRotationMini
	flagStateWall       = 1 << 6
	flagStateFloor      = 1 << 8
	flagActionForceLock = 1 << 11
	flagActionSoftDrop  = 1 << 12
	flagActionMove      = 1 << 13
	flagActionRotate    = 1 << 14
)

type engineConfig struct{ Config }

// woundTimer is one allspin wound row; the hole cell finds it after shifts.
type woundTimer struct {
	hole *tile
	amt  int
}

type Engine struct {
	cfg Config

	board      *board
	queue      *queue
	kick       kickTable
	falling    *piece
	held       Mino
	hasHeld    bool
	holdLocked bool
	ihsFlag    bool

	frame    int
	subframe float64
	flags    uint32

	gravity           increaseTracker
	garbageCap        increaseTracker
	garbageMultiplier increaseTracker

	garbage *garbageQueue
	igeh    *igeHandler
	stats   Stats

	lastSpin      SpinType
	lastLockX     int
	lastLockY     int
	tankPending   bool
	lastWasClear  bool
	lastWasAttack bool
	// cancelStreak resets when garbage is cleared and drives the zenith bag.
	cancelStreak int
	deathReason  string

	lastClearCount   int
	lastClearPiece   Mino
	lastClearSpin    string
	lastClearWasDupe bool
	wounds           []woundTimer

	garbageARE        int
	garbageAREBump    int
	areLockedUntil    int64
	lastReceivedCount int
	delayedLines      []pendingGarbageLine
	areLines          []pendingGarbageLine
	pcB2B             int
	b2bAt             int

	input struct {
		lHeld, rHeld bool
		lDAS, rDAS   float64
		lARR, rARR   float64
		lastShift    int
		keys         inputKeys
	}

	dead       bool
	deadFrame  int
	glock      float64
	trace      io.Writer
	eventFrame int
	attackSink func(AttackEvent)

	stock       int
	paused      bool
	duoPause    bool
	pauseFrames int
	spawnDelay  int
	areIssued   int64
	tickFrame   int64
	zenith      zenithState
	inSubframe  bool
	noMove      bool
	irsPending  int
	ihsPending  bool
}

type inputKeys struct {
	softDrop, hold, rotateCW, rotateCCW, rotate180 bool
}

func New(cfg Config) *Engine {
	if cfg.Width == 0 {
		cfg.Width = 10
	}
	if cfg.Height == 0 {
		cfg.Height = 20
	}
	if cfg.Buffer < 0 {
		cfg.Buffer = 20
	}
	if cfg.KickSet == "" {
		cfg.KickSet = "SRS+"
	}
	if cfg.Version == 0 {
		cfg.Version = 19
	}
	if cfg.LockResets < 0 {
		cfg.LockResets = 15
	}
	if cfg.LockTime < 0 {
		cfg.LockTime = 30
	}
	if cfg.GarbageSpeed == 0 {
		cfg.GarbageSpeed = 20
	}
	if cfg.GarbageHoleSize == 0 {
		cfg.GarbageHoleSize = 1
	}
	if cfg.GarbageEntry == "" {
		cfg.GarbageEntry = "instant"
	}
	if cfg.GarbageARE == 0 {
		cfg.GarbageARE = 5
	}
	if cfg.GarbageCap == 0 {
		cfg.GarbageCap = 8
	}
	if cfg.GarbageCapMax == 0 {
		cfg.GarbageCapMax = 40
	}
	if cfg.GarbageMultiplier == 0 {
		cfg.GarbageMultiplier = 1
	}
	if cfg.GarbageRounding == "" {
		cfg.GarbageRounding = "down"
	}
	if cfg.SpinBonuses == "" {
		cfg.SpinBonuses = "T-spins"
	}
	if cfg.ComboTable == "" {
		cfg.ComboTable = "multiplier"
	}
	if cfg.B2BChargeAt == 0 {
		cfg.B2BChargeAt = 4
	}
	if cfg.PassthroughMode == "" {
		cfg.PassthroughMode = "zero"
	}
	if cfg.ReceiveMultiplier == 0 {
		cfg.ReceiveMultiplier = 1
	}
	if cfg.StartLevel == 0 {
		cfg.StartLevel = 1
	}
	if cfg.LevelSpeed == 0 {
		cfg.LevelSpeed = 1
	}
	if cfg.LevelStaticSpeed == 0 {
		cfg.LevelStaticSpeed = 10
	}
	if cfg.LevelGBase == 0 {
		cfg.LevelGBase = 0.8
	}
	if cfg.LevelGSpeed == 0 {
		cfg.LevelGSpeed = 0.007
	}

	e := &Engine{cfg: cfg, stock: cfg.Stock, kick: kickTableFor(cfg.KickSet), garbageARE: cfg.GarbageARE, garbageAREBump: cfg.GarbageAREBump}
	e.board = newBoard(cfg.Width, cfg.Height, cfg.Buffer)
	e.board.loadMap(cfg.Map)
	e.queue = newQueue(cfg.Seed, cfg.BagType)
	e.queue.owner = e
	e.queue.noSZO = cfg.NoSZO
	e.queue.avoidSZO()
	e.gravity = newIncreaseTracker(cfg.Gravity, cfg.GravityIncrease, cfg.GravityMargin)
	e.garbageCap = newIncreaseTracker(float64(cfg.GarbageCap), cfg.GarbageCapIncrease, cfg.GarbageCapMargin)
	e.garbageMultiplier = newIncreaseTracker(cfg.GarbageMultiplier, cfg.GarbageIncrease, cfg.GarbageMargin)
	e.garbage = newGarbageQueue(garbageConfigFor(cfg))
	e.garbage.board = e.board
	e.garbage.stalePieces = &e.zenith.stalePieces
	e.b2bAt = cfg.B2BChargeAt
	e.igeh = newIGEHandler(cfg.Opponents, cfg.CollectAttacks)
	e.igeh.track = e.acksGarbage()
	e.init()
	return e
}

func garbageConfigFor(cfg Config) garbageConfig {
	return garbageConfig{
		seed:             cfg.GarbageSeed,
		boardWidth:       cfg.Width,
		speed:            cfg.GarbageSpeed,
		holeSize:         cfg.GarbageHoleSize,
		capAbsolute:      cfg.GarbageAbsoluteCap,
		capMax:           cfg.GarbageCapMax,
		queue:            cfg.GarbageQueue,
		openerPhase:      cfg.OpenerPhase,
		specialBonus:     cfg.GarbageSpecialBonus,
		cancelMultiplier: cfg.CancelMultiplier,
		zenithDuo:        cfg.ZenithDuo,
		zenith:           cfg.Zenith,
		zenithExpert:     cfg.ZenithExpert,
		zenithMessy:      cfg.ZenithMessy,
		doublehole:       cfg.ZenithDoublehole,
		instant:          cfg.GarbageEntry != "delayed" && cfg.GarbageEntry != "continuous",
		zenithVolatile:   cfg.ZenithVolatile,
		mod:              cfg.ZenithMod,
		phase:            cfg.GarbagePhase,
		rounding:         cfg.GarbageRounding,
		messiness:        cfg.Messiness,
	}
}

func (e *Engine) init() {
	if e.cfg.Zenith {
		e.zenith = zenithState{rank: 1, maxRank: 99999, receiveMultiplier: e.cfg.ReceiveMultiplier, reviveOtherAt: -1, reviveSelfAt: -1}
		e.garbage.phase = 165
	}
	e.stats = Stats{Combo: 0, B2B: 0}
	e.stats.Level = e.cfg.StartLevel
	e.stats.LevelLinesNeeded = 1
	e.levelLines(0, true, e.cfg.StartLevel)
	e.input.lastShift = -1
	e.lastClearCount = -1
	e.nextPiece()
}

func (e *Engine) Dead() bool { return e.dead }

func (e *Engine) DeathReason() string { return e.deathReason }

func (e *Engine) DeadFrame() int       { return e.deadFrame }
func (e *Engine) Frame() int           { return e.frame }
func (e *Engine) SetTrace(w io.Writer) { e.trace = w }
func (e *Engine) Stats() Stats         { return e.stats }

func (e *Engine) TakeAttacks() []Attack {
	sent := e.igeh.sent
	e.igeh.sent = nil
	return sent
}
func (e *Engine) Board() *board      { return e.board }
func (e *Engine) Falling() *piece    { return e.falling }
func (e *Engine) LastSpin() SpinType { return e.lastSpin }

type increaseTracker struct {
	value    float64
	increase float64
	margin   float64
	frame    int
}

func newIncreaseTracker(base, increase, margin float64) increaseTracker {
	return increaseTracker{value: base, increase: increase, margin: margin}
}

func (t *increaseTracker) tick() {
	t.frame++
	if float64(t.frame) > t.margin {
		t.value += t.increase / 60
	}
}

func (t *increaseTracker) get() float64 { return t.value }

func (e *Engine) advanceSubframe(to float64) {
	e.inSubframe = true
	defer func() { e.inSubframe = false }()
	if to <= e.subframe {
		return
	}
	delta := to - e.subframe
	e.processAllShift(delta)
	e.fall(delta)
	e.subframe = to
}

func (e *Engine) Tick(inputs []Input) {
	e.eventFrame = e.frame
	e.tickFrame = int64(e.frame) + 1
	if e.dead {
		for _, in := range inputs {
			if in.Type == "ige" {
				e.runInput(in)
			}
		}
		return
	}
	if e.trace != nil {
		defer e.traceTick()
	}
	if e.paused {
		if e.falling != nil && e.falling.safeLock > 0 {
			e.falling.safeLock--
		}
		e.subframe = 0
		for _, in := range inputs {
			if in.Subframe > e.subframe {
				e.processAllShift(in.Subframe - e.subframe)
				e.subframe = in.Subframe
			}
			e.runInput(in)
		}
		e.processAllShift(1 - e.subframe)
		e.subframe = 0
		e.frame++
		if e.duoPause {
			e.tickTrackers()
			e.processPausedGarbage()
			e.pumpGarbage()
			e.progressWounds()
			e.processDuoWaits()
			e.updateZenith()
			return
		}
		e.pauseFrames--
		e.tickTrackers()
		e.processPausedGarbage()
		e.pumpGarbage()
		e.progressWounds()
		if e.pauseFrames <= 0 {
			e.revive()
		}
		return
	}
	if e.spawnDelay > 0 {
		if e.falling != nil && e.falling.safeLock > 0 {
			e.falling.safeLock--
		}
		e.subframe = 0
		for _, in := range inputs {
			if in.Subframe > e.subframe {
				e.processAllShift(in.Subframe - e.subframe)
				e.subframe = in.Subframe
			}
			switch in.Type {
			case "ige":
				e.runInput(in)
			case "keydown":
				switch in.Key {
				case "moveLeft":
					e.activateShift(-1, in.Hoisted)
				case "moveRight":
					e.activateShift(1, in.Hoisted)
				case "softDrop":
					e.input.keys.softDrop = true
				case "rotateCW":
					e.input.keys.rotateCW = true
					if e.cfg.Handling.IRS == "tap" {
						e.irsPending++
					}
				case "rotateCCW":
					e.input.keys.rotateCCW = true
					if e.cfg.Handling.IRS == "tap" {
						e.irsPending--
					}
				case "rotate180":
					e.input.keys.rotate180 = true
					if e.cfg.Handling.IRS == "tap" {
						e.irsPending += 2
					}
				case "hold":
					e.input.keys.hold = true
					if e.cfg.Handling.IHS == "tap" {
						e.ihsPending = true
					}
				}
			case "keyup":
				e.keyup(in.Key, in.Subframe)
			}
		}
		e.noMove = true
		e.processAllShift(1 - e.subframe)
		e.noMove = false
		e.frame++
		e.spawnDelay--
		e.tickTrackers()
		if e.spawnDelay == 0 {
			e.pumpGarbageIssuedAfter(e.areIssued)
			e.flushTank()
			e.spawnFromQueue(true)
		}
		e.pumpGarbage()
		e.processGarbageARE()
		e.drainGarbage()
		e.explodeGarbage()
		e.updateZenith()
		e.progressWounds()
		e.processDuoWaits()
		return
	}
	e.subframe = 0
	for _, in := range inputs {
		if e.dead {
			return
		}
		e.advanceSubframe(in.Subframe)
		e.runInput(in)
	}
	e.frame++
	e.processAllShift(1 - e.subframe)
	e.fall(1 - e.subframe)
	e.pumpGarbage()
	e.processGarbageARE()
	e.drainGarbage()
	e.explodeGarbage()
	e.tickTrackers()
	e.updateZenith()
	e.progressWounds()
	e.processDuoWaits()
}

func (e *Engine) traceTick() {
	var symbol Mino
	x, y, rotation := 0, 0.0, 0
	if e.falling != nil {
		symbol, x, y, rotation = e.falling.symbol, e.falling.x, e.falling.y, e.falling.rotation
	}
	fmt.Fprintf(e.trace, "F %d %s %d %.2f %d %d %d %d %d %v %d %d %d %d %d %d %d\n", e.frame, symbol, x, y, rotation, e.stats.Lines, e.stats.Pieces, e.stats.GarbageReceive, e.stats.GarbageSent, e.paused, e.spawnDelay, e.board.garbageRows(), e.stats.Score, e.stats.Combo, e.stats.B2B, e.stats.Level, e.stats.TSpins)
}

func (e *Engine) tickTrackers() {
	e.gravity.tick()
	e.garbageMultiplier.tick()
	e.garbageCap.tick()
}

func (e *Engine) runInput(in Input) {
	switch in.Type {
	case "keydown":
		e.keydown(in.Key, in.Subframe, in.Hoisted)
	case "keyup":
		e.keyup(in.Key, in.Subframe)
	case "ige":
		e.ige(in.IGE)
	}
}

func (e *Engine) ige(ige IGEData) {
	switch ige.Type {
	case "target":
		e.igeh.setTargets(ige.Data.Targets)
		return
	case "kev":
		if ige.Data.Killer != 0 && ige.Data.Killer == e.cfg.GameID {
			e.stats.Kills++
			e.zenithAwardKill()
		}
		return
	case "interaction", "interaction_confirm":
	default:
		return
	}
	d := ige.Data
	switch d.Type {
	case "zenith.climb_pts":
		e.zenith.climbPts += d.exactAmount()
		return
	case "zenith.bonus":
		e.zenithGiveBonus(d.exactAmount(), true)
		return
	case "zenith.incapacitated":
		e.duoIncapacitateOther()
		return
	case "zenith.revive":
		e.duoReviveSelf()
		return
	case "zenith.attack":
		e.zenithReceiveAttack(int(d.exactAmount()))
		return
	}
	if d.Type != "garbage" {
		return
	}
	switch ige.Type {
	case "interaction":
		amount := d.Amount
		if e.acksGarbage() {
			amount = e.igeh.receive(d.GameID, d.AckIID, d.IID, d.Amount)
		}
		phase := 0
		if e.cfg.Zenith {
			var amplified int
			amplified, phase = e.zenithAmplifyIncoming(amount, d.ZenithAltitude)
			if amplified > 0 {
				amount = amplified
			} else {
				amount = 0
			}
		} else if e.cfg.ReceiveMultiplier != 1 {
			amount = e.garbage.round(float64(amount) * e.cfg.ReceiveMultiplier)
		}
		if d.CID == 0 && !e.cfg.Zenith {
			e.stats.GarbageReceive += amount
		}
		if cap := e.cfg.GarbageAbsoluteCap; cap > 0 {
			pending := e.garbage.size()
			if pending >= cap {
				return
			}
			if pending+amount > cap {
				amount = cap - pending
			}
		}
		if amount > 0 {
			size := d.Size
			if size == 0 {
				size = e.cfg.GarbageHoleSize
			}
			e.garbage.receive(int64(e.frame), incomingGarbage{
				amount: amount,
				size:   size,
				cid:    d.CID,
				gameid: d.GameID,
				phase:  phase,
			})
		}
	case "interaction_confirm":
		e.stats.GarbageReceive += e.garbage.confirm(d.CID, d.GameID, int64(e.frame))
	}
}

// exactAmount is the fractional amt a zenith IGE can carry.
func (d IGEInner) exactAmount() float64 {
	if d.AmountExact != 0 || d.Amount == 0 {
		return d.AmountExact
	}
	return float64(d.Amount)
}

// acksGarbage reports whether the client tracks garbage acknowledgements for
// the configured passthrough mode.
func (e *Engine) acksGarbage() bool {
	return e.cfg.Passthrough && (e.cfg.PassthroughMode == "zero" || e.cfg.PassthroughMode == "consistent")
}

func (e *Engine) processSubframe(subframe float64) {
	if subframe <= e.subframe {
		return
	}
	delta := subframe - e.subframe
	e.processAllShift(delta)
	e.fall(delta)
	e.subframe = subframe
}

func (e *Engine) keydown(key string, subframe float64, hoisted bool) {
	e.processSubframe(subframe)
	switch key {
	case "moveLeft", "moveRight", "softDrop":
		e.stats.Inputs++
	case "rotateCCW", "rotateCW":
		if !e.paused {
			e.stats.Inputs++
		}
	case "rotate180":
		if !e.paused && e.cfg.Allow180 {
			e.stats.Inputs++
		}
	case "hardDrop":
		if !e.paused && e.cfg.AllowHardDrop && e.falling.safeLock == 0 {
			e.stats.Inputs++
		}
	case "hold":
		if !e.paused {
			e.stats.Inputs++
		}
	}
	switch key {
	case "moveLeft":
		if e.falling != nil {
			e.falling.keys++
		}
		e.activateShift(-1, hoisted)
		e.internalShift()
	case "moveRight":
		if e.falling != nil {
			e.falling.keys++
		}
		e.activateShift(1, hoisted)
		e.internalShift()
	case "softDrop":
		e.input.keys.softDrop = true
	case "rotateCCW":
		e.input.keys.rotateCCW = true
		if !e.paused && e.falling != nil {
			e.falling.keys++
			e.rotate(-1, false)
		}
	case "rotateCW":
		e.input.keys.rotateCW = true
		if !e.paused && e.falling != nil {
			e.falling.keys++
			e.rotate(1, false)
		}
	case "rotate180":
		e.input.keys.rotate180 = true
		if !e.paused && e.cfg.Allow180 && e.falling != nil {
			e.falling.keys += 2
			e.rotate(2, false)
		}
	case "hardDrop":
		if e.paused || !e.cfg.AllowHardDrop || e.falling == nil || e.falling.safeLock != 0 {
			return
		}
		e.hardDrop()
	case "hold":
		e.input.keys.hold = true
		if !e.paused {
			e.hold()
		}
	}
}

func (e *Engine) heldRotationCount() int {
	n := 0
	if e.input.keys.rotateCW {
		n++
	}
	if e.input.keys.rotateCCW {
		n--
	}
	if e.input.keys.rotate180 {
		n += 2
	}
	return ((n % 4) + 4) % 4
}

func (e *Engine) keyup(key string, subframe float64) {
	e.processSubframe(subframe)
	switch key {
	case "moveLeft":
		e.input.lHeld = false
		e.input.lDAS = 0
		if e.input.rHeld {
			e.input.lastShift = 1
		}
		if e.cfg.Handling.Cancel {
			e.input.rARR = e.cfg.Handling.ARR
			e.input.rDAS = 0
		}
	case "moveRight":
		e.input.rHeld = false
		e.input.rDAS = 0
		if e.input.lHeld {
			e.input.lastShift = -1
		}
		if e.cfg.Handling.Cancel {
			e.input.lARR = e.cfg.Handling.ARR
			e.input.lDAS = 0
		}
	case "softDrop":
		e.flags |= flagActionSoftDrop
		e.input.keys.softDrop = false
	case "rotateCCW":
		e.input.keys.rotateCCW = false
	case "rotateCW":
		e.input.keys.rotateCW = false
	case "rotate180":
		e.input.keys.rotate180 = false
	case "hold":
		e.input.keys.hold = false
	}
}

func (e *Engine) activateShift(dir int, hoisted bool) {
	var das float64
	if hoisted {
		das = e.cfg.Handling.DAS - e.cfg.Handling.DCD
	}
	if dir < 0 {
		e.input.lHeld = true
		e.input.lDAS = das
		e.input.lARR = e.cfg.Handling.ARR
	} else {
		e.input.rHeld = true
		e.input.rDAS = das
		e.input.rARR = e.cfg.Handling.ARR
	}
	e.input.lastShift = dir
}

func (e *Engine) internalShift() bool {
	if e.dead || e.noMove || e.paused {
		return false
	}
	e.flags |= flagActionMove
	dir := e.input.lastShift
	if e.falling == nil {
		return false
	}
	if e.board.legal(e.falling.absoluteAt(e.falling.x+dir, e.falling.y, e.falling.rotation)) {
		e.falling.x += dir
		if e.falling.lockResets < 31 {
			e.falling.lockResets++
		}
		e.flags &^= flagRotationAll | flagStateWall
		e.lastSpin = SpinNone
		if e.cfg.Version >= 17 && e.is20G() {
			e.slamToFloor()
		}
		if !e.shouldLock() {
			e.falling.locking = 0
		}
		return true
	}
	e.flags |= flagStateWall
	return false
}

func (e *Engine) processShift(left bool, delta float64) {
	held := e.input.rHeld
	das := &e.input.rDAS
	arr := &e.input.rARR
	dir := 1
	if left {
		held = e.input.lHeld
		das = &e.input.lDAS
		arr = &e.input.lARR
		dir = -1
	}
	if !held || e.input.lastShift != dir {
		return
	}
	arrDelta := math.Max(0, delta-math.Max(0, e.cfg.Handling.DAS-*das))
	if *das < e.cfg.Handling.DAS {
		*das = math.Min(*das+delta, e.cfg.Handling.DAS)
	}
	if *das < e.cfg.Handling.DAS {
		return
	}
	if e.spawnDelay > 0 || e.paused {
		return
	}
	if e.cfg.Version >= 15 {
		*arr += arrDelta
	} else {
		*arr += delta
	}
	if *arr < e.cfg.Handling.ARR {
		return
	}
	mult := e.board.width
	if e.cfg.Handling.ARR != 0 {
		mult = int(*arr / e.cfg.Handling.ARR)
	}
	*arr -= e.cfg.Handling.ARR * float64(mult)
	for i := 0; i < mult; i++ {
		e.internalShift()
	}
}

func (e *Engine) processAllShift(delta float64) {
	e.processShift(true, delta)
	e.processShift(false, delta)
}

func (e *Engine) hardDrop() {
	for e.internalFall(1) {
		e.stats.Score += scoreHardDrop
		if e.cfg.Version < 17 && e.input.keys.softDrop {
			e.stats.Score += scoreSoftDrop
		}
	}
	e.lock(true)
}

func (e *Engine) is20G() bool {
	h := float64(e.board.height)
	g := e.effectiveGravity()
	high := g >= h
	gravityMay := e.cfg.Version < 18 || e.cfg.GravityMay20G
	if e.input.keys.softDrop {
		allowed := e.cfg.Version < 18 || e.cfg.Handling.May20G || (high && gravityMay)
		return (e.cfg.Handling.SDF == 41 || g*e.cfg.Handling.SDF >= h) && allowed
	}
	return high && gravityMay
}

func (e *Engine) shouldLock() bool {
	if e.cfg.InfiniteMovement {
		return false
	}
	return e.falling.lockResets >= e.cfg.LockResets
}

func (e *Engine) shouldFallFaster() bool {
	if e.cfg.InfiniteMovement {
		return false
	}
	return e.falling.rotResets > e.cfg.LockResets+15
}

func (e *Engine) effectiveGravity() float64 {
	if e.glock <= 0 {
		return e.gravity.get()
	}
	if e.glock <= 180 {
		return math.Pow(1-float64(e.glock)/180, 2) * e.gravity.get()
	}
	return 0
}

func (e *Engine) internalFall(value float64) bool {
	p := e.falling
	y1 := math.Round(1e6*(p.y-value)) / 1e6
	y2 := p.y - 1
	if y1 == math.Trunc(y1) {
		y1 -= 1e-6
	}
	if y2 == math.Trunc(y2) {
		y2 += 2e-6
	}
	if !e.board.legal(p.absoluteAt(p.x, y1, p.rotation)) || !e.board.legal(p.absoluteAt(p.x, y2, p.rotation)) {
		return false
	}
	highest := p.highestY
	if highest > int(y1) {
		p.highestY = int(math.Floor(y1))
	}
	crossedRow := math.Ceil(y1) != math.Ceil(p.y)
	p.y = y1
	if crossedRow {
		e.lastSpin = SpinNone
	}
	e.flags &^= flagStateFloor
	if int(y1) < highest || e.cfg.InfiniteMovement {
		p.lockResets = 0
		p.rotResets = 0
	}
	return true
}

func (e *Engine) internalLock(subframe float64) bool {
	if e.cfg.Version >= 15 {
		e.falling.locking += subframe
	} else {
		e.falling.locking++
	}
	return e.falling.locking > e.cfg.LockTime || e.flags&flagActionForceLock != 0 || e.shouldLock()
}

func (e *Engine) fall(subframe float64) {
	p := e.falling
	if p == nil || e.dead {
		return
	}
	if p.safeLock > 0 {
		p.safeLock--
	}
	fall := e.effectiveGravity() * subframe
	if e.glock > 0 {
		e.glock -= subframe
	}
	if e.glock < 0 {
		e.glock = 0
	}
	if e.input.keys.softDrop {
		if e.cfg.Handling.SDF == 41 {
			fall = 400 * subframe
		} else {
			fall *= e.cfg.Handling.SDF
			fall = math.Max(fall, 0.05*e.cfg.Handling.SDF)
		}
	}
	if e.shouldLock() && !e.board.legal(p.absoluteAt(p.x, p.y-1, p.rotation)) {
		fall = 20
		e.flags |= flagActionForceLock
	}
	if e.shouldFallFaster() {
		fall += 0.5 * subframe * float64(p.rotResets-(e.cfg.LockResets+15))
	}
	for dropFactor := fall; dropFactor > 0; dropFactor -= math.Min(1, dropFactor) {
		y := p.y
		if !e.internalFall(math.Min(1, dropFactor)) {
			if e.internalLock(subframe) {
				if e.cfg.Handling.SafeLock {
					p.safeLock = 7
				}
				e.lock(false)
			}
			return
		}
		if math.Ceil(y) != math.Ceil(p.y) {
			e.flags &^= flagRotationAll
			if e.input.keys.softDrop {
				e.stats.Score += scoreSoftDrop
			}
		}
	}
}

func (e *Engine) slamToFloor() {
	for e.internalFall(1) {
		if e.input.keys.softDrop {
			e.stats.Score += scoreSoftDrop
		}
	}
}

func (e *Engine) rotate(amount int, isIRS bool) bool {
	p := e.falling
	if p == nil {
		return false
	}
	from := p.rotation
	to := ((p.rotation+amount)%4 + 4) % 4
	e.flags |= flagActionMove | flagActionRotate
	maxMovement := !e.cfg.InfiniteMovement && p.totalRotations > e.cfg.LockResets+15
	fromOff := e.kick.offset(p.symbol, p.rotation)
	toOff := e.kick.offset(p.symbol, to)
	k := performKick(e.kick, p.symbol, p.x, p.y, toOff[0]-fromOff[0], toOff[1]-fromOff[1], maxMovement, p.shape.rotation(to), p.rotation, to, e.board)
	if !k.ok {
		return false
	}
	p.x = int(math.Round(k.x))
	p.y = k.y
	p.rotation = to
	if amount >= 2 {
		e.flags |= flagRotation180
	}
	if amount == 1 || (amount >= 2 && to > from) {
		e.flags |= flagRotationRight
	} else {
		e.flags |= flagRotationLeft
	}
	e.flags &^= flagRotationSpin | flagRotationMini
	if p.lockResets < 31 {
		p.lockResets++
	}
	if p.rotResets < 63 {
		p.rotResets++
	}
	spin := e.detectSpin(k)
	e.lastSpin = spin
	if spin != SpinNone {
		e.flags |= flagRotationSpin
		if spin == SpinMini {
			e.flags |= flagRotationMini
		}
	}
	p.totalRotations++
	e.duoIncrement("rotate", 1)
	if p.symbol == MinoT {
		e.duoNix("tnorotate", 0)
	}
	e.dcd()
	if !e.shouldLock() {
		p.locking = 0
	}
	return true
}

func (e *Engine) dcd() {
	if e.flags&flagStateWall == 0 || e.cfg.Handling.DCD == 0 {
		return
	}
	e.input.lDAS = math.Min(e.input.lDAS, e.cfg.Handling.DAS-e.cfg.Handling.DCD)
	e.input.lARR = e.cfg.Handling.ARR
	e.input.rDAS = math.Min(e.input.rDAS, e.cfg.Handling.DAS-e.cfg.Handling.DCD)
	e.input.rARR = e.cfg.Handling.ARR
}

func (e *Engine) detectSpin(k kickResult) SpinType {
	bonuses := e.cfg.SpinBonuses
	if bonuses == "none" || !e.spinbonusApplies(e.falling.symbol) {
		return SpinNone
	}
	switch bonuses {
	case "stupid":
		if !e.board.legal(e.falling.absoluteAt(e.falling.x, e.falling.y-1, e.falling.rotation)) {
			return SpinNormal
		}
		return SpinNone
	case "handheld", "T-spins":
		return e.detectSpinFromCorners(k)
	case "T-spins+":
		if spin := e.detectSpinFromCorners(k); spin != SpinNone {
			return spin
		}
		if e.isAllSpinPosition() {
			return SpinMini
		}
		return SpinNone
	}
	allSpin := e.isAllSpinPosition()
	fallbackMini := bonuses == "mini-only" || bonuses == "all-mini" ||
		bonuses == "all-mini+" || (bonuses == "all+" && e.falling.symbol == MinoT)
	if e.spinbonusMini(e.falling.symbol) {
		spin := e.detectSpinFromCorners(k)
		if spin != SpinNone && bonuses == "mini-only" {
			return SpinMini
		}
		if spin != SpinNone || bonuses == "all-mini" || bonuses == "all" {
			return spin
		}
	}
	if !allSpin {
		return SpinNone
	}
	if fallbackMini {
		return SpinMini
	}
	return SpinNormal
}

func (e *Engine) isAllSpinPosition() bool {
	for _, dx := range []int{-1, 1} {
		if e.board.legal(e.falling.absoluteAt(e.falling.x+dx, e.falling.y, e.falling.rotation)) {
			return false
		}
	}
	for _, dy := range []float64{-1, 1} {
		if e.board.legal(e.falling.absoluteAt(e.falling.x, e.falling.y+dy, e.falling.rotation)) {
			return false
		}
	}
	return true
}

func (e *Engine) detectSpinFromCorners(k kickResult) SpinType {
	p := e.falling
	if e.board.legal(e.falling.absoluteAt(p.x, p.y-1, p.rotation)) {
		return SpinNone
	}
	corners, frontCorners := 0, 0
	table := data.CornerTable[string(p.symbol)]
	if len(table) == 0 {
		return SpinNone
	}
	rots := table[p.rotation]
	for i := 0; i < 4; i++ {
		if i >= len(rots) {
			break
		}
		entry := rots[i]
		if len(entry) < 2 {
			continue
		}
		x := p.x + entry[0] + 1
		y := int(math.Floor(p.y)) - entry[1] - 1
		if e.board.occupied(x, y) {
			corners++
			if len(entry) >= 4 && (p.rotation == entry[2] || p.rotation == entry[3]) {
				frontCorners++
			}
		}
	}
	if corners < 3 {
		return SpinNone
	}
	spin := SpinNormal
	mini := e.spinbonusMini(p.symbol) && frontCorners != 2
	if mini {
		spin = SpinMini
	}
	if k.index == 3 {
		spin = SpinNormal
	}
	return spin
}

func (e *Engine) spinbonusApplies(m Mino) bool {
	rules, ok := data.SpinbonusRules[e.cfg.SpinBonuses]
	if !ok {
		return false
	}
	for _, s := range rules.Types {
		if s == string(m) {
			return true
		}
	}
	return false
}

func (e *Engine) spinbonusMini(m Mino) bool {
	rules, ok := data.SpinbonusRules[e.cfg.SpinBonuses]
	if !ok {
		return false
	}
	for _, s := range rules.TypesMini {
		if s == string(m) {
			return true
		}
	}
	return false
}
