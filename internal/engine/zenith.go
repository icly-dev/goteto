package engine

import (
	"math"
	"strings"
)

var zenithFloorDistance = []float64{0, 50, 150, 300, 450, 650, 850, 1100, 1350, 1650, math.Inf(1)}

var zenithTargetingGrace = []float64{0, 4.8, 3.9, 2.1, 1.4, 1.3, 0.9, 0.6, 0.4, 0.3, 0.2}

var zenithTargetingGraceRevEx = []float64{0, 1, 0.9, 0.8, 0.7, 0.6, 0.5, 0.4, 0.3, 0.2, 0.1}

var zenithGRLockDelay = []int{0, 24, 22, 20, 18, 16, 15, 14, 13, 12, 11}

var zenithGravityBumps = []float64{0, 0.48, 0.3, 0.3, 0.3, 0.3, 0.3, 0.3, 0.3, 0.3, 0.3}

var zenithGLockDelay = []int{0, 30, 29, 28, 27, 26, 24, 22, 20, 18, 16}

func zenithFloorLevel(altitude float64) int {
	level := 0
	for _, distance := range zenithFloorDistance {
		if altitude >= distance {
			level++
		}
	}
	if level == 0 {
		return 1
	}
	return level
}

func zenithSpeedCap(altitude float64) float64 {
	next := math.Inf(1)
	for _, distance := range zenithFloorDistance {
		if altitude < distance {
			next = distance
			break
		}
	}
	cap := math.Max(0, math.Min(1, (next-altitude)/5-0.2))
	return cap
}

func (e *Engine) zenithAwardLines(lines int, giveBonus bool) {
	if !e.cfg.Zenith {
		return
	}
	rank := e.zenith.rank
	bonus := 0.0
	if giveBonus {
		bonus = 0.25 * math.Floor(rank) * float64(lines)
	}
	next := math.Inf(1)
	for _, distance := range zenithFloorDistance {
		if e.zenith.altitude < distance {
			next = distance
			break
		}
	}
	gap := next - e.zenith.altitude - bonus - e.zenith.bonusRemaining
	if gap >= 0 && gap <= 2 {
		bonus += 3
	}
	e.zenithGiveBonus(bonus, false)
	if e.zenith.altitude >= 800 && e.stats.GarbageCleared < 5 && e.cfg.ZenithMod == "allspin_reversed" {
		return
	}
	e.zenith.climbPts += float64(lines) + 0.05
}

func (e *Engine) zenithAwardKill() {
	if !e.cfg.Zenith {
		return
	}
	bonus := 0.25 * math.Floor(e.zenith.rank)
	if e.cfg.ZenithMod == "expert_reversed" {
		bonus *= 8
	} else {
		bonus *= 15
	}
	e.zenithGiveBonus(bonus, false)
}

func (e *Engine) zenithGiveBonus(bonus float64, fromAlly bool) {
	bonus *= e.duoBonusSpeedModifier()
	e.zenith.bonusRemaining += bonus
	if bonus == 0 {
		return
	}
	if fromAlly {
		e.zenith.bonusFromAlly += bonus
	} else {
		e.zenith.totalBonus += bonus
	}
}

func (e *Engine) duoBonusSpeedModifier() float64 {
	if e.cfg.ZenithMod != "duo_reversed" {
		return 1
	}
	if !e.zenith.incapacitated && !e.zenith.allyIncapacitated {
		return 1
	}
	elapsed := int64(e.frame) - e.zenith.aloneSince
	if elapsed >= 60 {
		return 0
	}
	return 1 - float64(elapsed)/60
}

func (e *Engine) zenithAwardHasBeenAttacked(amount int) {
	if !e.cfg.Zenith {
		return
	}
	e.zenith.lastAttackTime = int64(e.frame)
	gain := 18 - e.zenith.targetingGrace
	if amount < gain {
		gain = amount
	}
	if gain > 0 {
		e.zenith.targetingGrace += gain
	}
}

func (e *Engine) updateZenith() {
	if !e.cfg.Zenith {
		return
	}
	frame := int64(e.frame)
	if stale := frame - e.zenith.staleTime; stale > 0 && stale%1800 == 0 {
		e.cancelStreak += 5
	}
	tier := math.Floor(e.zenith.rank)
	if frame >= e.zenith.rankLockedUntil {
		bump := 3.0
		if e.cfg.ZenithMod == "duo_reversed" || e.cfg.ZenithExpert {
			bump = 5
		}
		e.zenith.climbPts -= bump * (tier*tier + tier) / 3600
	}
	promote := 4 * tier
	demote := 4 * (tier - 1)
	if tier >= e.zenith.maxRank && e.zenith.climbPts > promote-0.05 {
		e.zenith.climbPts = promote - 0.05
	}
	if e.zenith.climbPts < 0 {
		if tier <= 1 {
			e.zenith.climbPts = 0
		} else {
			e.zenith.climbPts += demote
			e.zenith.lastPromote = false
			tier--
		}
	} else if e.zenith.climbPts >= promote {
		e.zenith.climbPts -= promote
		e.zenith.lastPromote = true
		lock := 60 * (5 - e.zenith.promotionFatigue)
		if lock < 60 {
			lock = 60
		}
		e.zenith.rankLockedUntil = frame + int64(lock)
		e.zenith.promotionFatigue++
		tier++
	}
	if e.zenith.lastPromote && e.zenith.climbPts >= 2*(tier-1) {
		e.zenith.promotionFatigue = 0
	}
	e.zenith.rank = tier + e.zenith.climbPts/(4*tier)
	if e.zenith.rank > e.zenith.peakRank {
		e.zenith.peakRank = e.zenith.rank
	}
	altitude := e.zenith.altitude
	floor := zenithFloorLevel(altitude)
	if e.cfg.ZenithMod == "expert_reversed" {
		drop := 0.05 * (float64(floor*floor) + float64(floor) + 10) / 60
		e.zenith.altitude = math.Max(zenithFloorDistance[floor-1], altitude-drop)
	} else {
		e.zenith.altitude += 0.25 * tier / 60 * zenithSpeedCap(altitude)
	}
	if e.zenith.bonusRemaining > 0 {
		if e.zenith.bonusRemaining <= 0.05 {
			e.zenith.altitude += e.zenith.bonusRemaining
			e.zenith.bonusRemaining = 0
		} else {
			step := math.Min(10, 0.1*e.zenith.bonusRemaining)
			e.zenith.altitude += step
			e.zenith.bonusRemaining -= step
		}
	}
	if floor != e.zenith.floor {
		e.zenith.floor = floor
		e.zenith.lastFloorChange = frame
		if floor == 1 {
			e.glock = 240
		}
		if e.cfg.ZenithGravity {
			e.gravity.value += zenithGravityBumps[minInt(floor, len(zenithGravityBumps)-1)]
			e.cfg.LockTime = float64(zenithGLockDelay[minInt(floor, len(zenithGLockDelay)-1)])
		} else if e.cfg.ZenithMod == "gravity_reversed" {
			e.gravity.value = 20
			e.cfg.LockTime = float64(zenithGRLockDelay[minInt(floor, len(zenithGRLockDelay)-1)])
		}
	}
	if e.cfg.ZenithMod == "expert_reversed" && frame-e.zenith.lastFloorChange > 3600 {
		e.zenith.receiveMultiplier += 0.005 / 60
	}
	grace := zenithTargetingGrace
	if len(e.cfg.ZenithGrace) > 0 {
		grace = e.cfg.ZenithGrace
	}
	if e.cfg.ZenithMod == "expert_reversed" {
		grace = zenithTargetingGraceRevEx
	}
	e.garbage.altitude = e.zenith.altitude
	level := floor
	if level >= len(grace) {
		level = len(grace) - 1
	}
	window := int64(60 * grace[level])
	if e.zenith.targetingGrace > 0 && frame >= e.zenith.lastAttackTime+window {
		e.zenith.targetingGrace--
		e.zenith.lastAttackTime = frame
	}
	inner := 0.03 * float64(level)
	if e.cfg.ZenithExpert {
		inner = 0.05 * float64(level)
	}
	extra := 0.0
	if e.cfg.ZenithMessy {
		if e.cfg.ZenithMod == "messy_reversed" {
			extra += 1
		} else {
			extra += 0.25
		}
	}
	if e.cfg.ZenithMod == "allspin_reversed" {
		extra += 0.3
	}
	change := 2.5 * (inner + extra)
	if e.zenith.maxMessy {
		change = 1
		inner = 1
	}
	e.garbage.config.messiness.Change = change
	e.garbage.config.messiness.Within = inner + extra
	e.garbage.config.messiness.Center = inner+extra <= 0.15 && level <= 5
	favour := 33 - 3*level
	if e.cfg.ZenithExpert {
		favour = -3 * level
	}
	if e.cfg.ZenithMessy {
		favour -= 25
	}
	if e.cfg.ZenithMod == "volatile_reversed" {
		favour = 50
		e.garbage.config.messiness.Center = true
	}
	e.garbage.favor = int(favour)
	e.garbage.grace = e.zenith.targetingGrace
	phase := float64(165 - 15*level)
	if e.cfg.ZenithExpert {
		phase = float64(66 - 6*level)
	}
	if strings.Contains(e.cfg.ZenithMod, "_reversed") && !e.cfg.ZenithExpert {
		switch e.cfg.ZenithMod {
		case "messy_reversed", "volatile_reversed", "doublehole_reversed":
			phase = 75
		default:
			if len(zenithReversedPhase) > level {
				phase = zenithReversedPhase[level]
			}
		}
	}
	e.garbage.phase = int(phase)
	if e.duoActive() {
		if frame%15 == 0 {
			e.duoTimers()
		}
		e.duoClearPromptStuns()
		if e.zenith.incapacitated && e.zenith.allyIncapacitated {
			e.duoGameOver("garbagesmash")
			return
		}
	}
	e.applyZenithFatigue()
}

var zenithReversedPhase = []float64{75, 75, 75, 75, 75, 75, 75, 60, 45, 30, 15}

type zenithState struct {
	rank              float64
	climbPts          float64
	altitude          float64
	peakRank          float64
	maxRank           float64
	rankLockedUntil   int64
	promotionFatigue  int
	lastPromote       bool
	bonusRemaining    float64
	targetingGrace    int
	floor             int
	lastCancel        int64
	lastAttackTime    int64
	maxMessy          bool
	blighted          bool
	lastFloorChange   int64
	receiveMultiplier float64
	staleTime         int64
	stalePieces       int
	quadCols          []int
	ljCols            []int
	szCols            []int
	szSick            []Mino

	allyIncapacitated bool
	incapacitated     bool
	aloneSince        int64
	reviveLevel       int
	revives           int
	revivesTotal      int
	revivesMaxOfBoth  int
	revivePrompts     []revivePrompt
	promptStartTime   int64
	highestRevive     float64
	quadBuckets       []int
	spinBuckets       []string
	reviveOtherAt     int64
	reviveSelfAt      int64
	lastPieceTime     int64
	top3RowsSince     int64
	hasTop3RowsSince  bool
	noGarbageSince    int64
	hasNoGarbageSince bool
	noRevive          bool
	bonusFromAlly     float64
	totalBonus        float64
	lastDoublePiece   Mino
}

var zenithCancelingFatigueBumpCap = []float64{4, 4, 5, 6, 7, 8, 9, 10, math.Inf(1), math.Inf(1), math.Inf(1)}

// zenithReceiveAttack rises the rows immediately, holes from the shared chooser.
func (e *Engine) zenithReceiveAttack(amount int) {
	if amount <= 0 {
		return
	}
	qs := e.garbage
	frame := int64(e.frame)
	if timeout := qs.config.messiness.Timeout; timeout > 0 && frame >= qs.lastTankTime+timeout {
		qs.nextColumn()
	}
	qs.lastTankTime = frame
	size := e.cfg.GarbageHoleSize
	for i := 0; i < amount; i++ {
		column := qs.lastColumn
		if !qs.hasLastColumn || qs.rng.nextFloat() < qs.config.messiness.Within {
			column = qs.nextColumn()
		}
		if e.dead {
			return
		}
		if e.board.topRowFull() {
			e.lose(e.topoutReason("garbagesmash"))
			return
		}
		e.lastWasAttack = true
		e.board.insertGarbage(1, qs.rowHoles(column, size), e.cfg.UseBombs, "aboveUnclearable")
		e.pushUpFallingIfNeeded()
	}
	if qs.rng.nextFloat() < qs.config.messiness.Change {
		qs.nextColumn()
	}
}

// garbageDelay halves the phase while a long cancel streak is up.
func (e *Engine) garbageDelay() int {
	phase := e.garbage.phase
	if e.cancelStreak >= 25 && !e.cfg.ZenithVolatile {
		phase /= 2
	}
	return phase
}

func (e *Engine) zenithAmplifyIncoming(amount int, fromAltitude float64) (int, int) {
	altitude := e.zenith.altitude
	if altitude <= 0 {
		return e.garbage.round(float64(amount) * e.zenith.receiveMultiplier), e.garbageDelay()
	}
	from := math.Max(math.Min(3500, fromAltitude), math.Min(2000, altitude-1000))
	grown := float64(amount)
	if from < altitude {
		grown *= 1 + (0.004*(altitude-from)*(altitude-from))/(altitude+from)
	}
	if e.cfg.ZenithDuo && e.zenith.allyIncapacitated {
		grown *= 1.5
	}
	weight := 0.001
	if e.cfg.ZenithVolatile && !e.cfg.ZenithAllSpin {
		weight = 0.0003
	}
	if !e.cfg.ZenithVolatile && e.cfg.ZenithAllSpin {
		weight = 0.002
	}
	streak := float64(e.cancelStreak)
	combined := grown + weight*streak*streak
	capped := zenithCancelingFatigueBumpCap[e.zenith.floor]
	if e.garbage.windupUntil >= int64(e.frame) && capped > 6 {
		capped = 6
	}
	if e.cfg.ZenithVolatile {
		capped *= 2
	}
	if raised := math.Min(combined, capped); raised > grown {
		grown = raised
	}
	if e.cfg.ZenithDuo && (e.zenith.totalBonus != 0 || e.zenith.bonusFromAlly != 0) {
		share := e.zenith.totalBonus / (e.zenith.totalBonus + e.zenith.bonusFromAlly)
		if share <= 0.2 {
			grown *= share - 0.2 + 0.75
		}
	}
	if e.zenith.targetingGrace > 8 {
		grown *= 1 - 0.05*float64(e.zenith.targetingGrace-8)
	}
	return e.garbage.round(grown * e.zenith.receiveMultiplier), e.garbageDelay()
}
