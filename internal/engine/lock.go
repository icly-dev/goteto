package engine

import (
	"fmt"
	"math"
)

func (e *Engine) nextPiece() {
	e.spawnFromQueue(false)
}

// spawnFromQueue skips the pre-rotation blockout check after a waited ARE.
func (e *Engine) spawnFromQueue(fromAre bool) {
	p := e.queue.next()
	e.initiatePiece(p, false, fromAre)
}

func (e *Engine) initiatePiece(symbol Mino, isHold, fromAre bool) {
	hitWall := e.flags&flagStateWall != 0
	e.flags &^= flagRotationAll | flagStateWall | flagStateFloor | flagActionForceLock | flagActionSoftDrop | flagActionMove | flagActionRotate
	if hitWall && e.cfg.Handling.DCD != 0 {
		e.input.lDAS = math.Min(e.input.lDAS, e.cfg.Handling.DAS-e.cfg.Handling.DCD)
		e.input.rDAS = math.Min(e.input.rDAS, e.cfg.Handling.DAS-e.cfg.Handling.DCD)
		e.input.lARR = e.cfg.Handling.ARR
		e.input.rARR = e.cfg.Handling.ARR
	}
	if !isHold {
		e.holdLocked = false
	}
	prevSafeLock := 0
	if e.falling != nil {
		prevSafeLock = e.falling.safeLock
	}
	e.falling = newPiece(symbol, e.board.width, e.board.height, e.kick)
	e.falling.safeLock = prevSafeLock
	if !fromAre && !e.resolveBlockout() {
		e.ihsFlag = !e.ihsFlag
		return
	}
	if e.ihsFlag {
		e.ihsFlag = false
		e.holdFrom(fromAre)
		return
	}
	irs, ihs := e.irsPending, e.ihsPending
	e.irsPending, e.ihsPending = 0, false
	if e.cfg.Handling.IRS == "hold" {
		irs = e.heldRotationCount()
	}
	if e.cfg.Handling.IHS == "hold" {
		ihs = e.input.keys.hold
	}
	if ihs && !isHold {
		e.holdFrom(fromAre)
	}
	for irs != 0 {
		dir := 1
		if irs < 0 {
			dir = -1
		}
		e.rotate(dir, true)
		irs -= dir
	}
	if !e.resolveBlockout() {
		return
	}
	e.lastWasAttack = false
	if e.cfg.Version >= 17 && e.is20G() {
		e.slamToFloor()
	}
}

// resolveBlockout shoves the piece up through the stack while clutch is available.
func (e *Engine) resolveBlockout() bool {
	if e.board.legal(e.falling.absolute()) {
		return true
	}
	if e.cfg.Clutch && e.lastWasClear {
		origY, origHY := e.falling.y, e.falling.highestY
		for e.falling.y < float64(e.board.fullHeight()) {
			e.falling.y++
			e.falling.highestY++
			if e.board.legal(e.falling.absolute()) {
				return true
			}
		}
		e.falling.y, e.falling.highestY = origY, origHY
	}
	e.lose(e.blockoutReason())
	return false
}

func (e *Engine) blockoutReason() string {
	if e.lastWasAttack {
		return e.topoutReason("garbagesmash")
	}
	return e.topoutReason("topout")
}

func (e *Engine) topoutReason(reason string) string {
	if e.cfg.TopoutIsClear {
		return "topout_clear"
	}
	return reason
}

func (e *Engine) hold() bool {
	return e.holdFrom(false)
}

func (e *Engine) holdFrom(fromAre bool) bool {
	if !e.cfg.DisplayHold || e.holdLocked {
		return false
	}
	if e.hasHeld {
		save := e.held
		e.held = e.falling.symbol
		e.initiatePiece(save, true, fromAre)
	} else {
		e.held = e.falling.symbol
		e.hasHeld = true
		e.spawnFromQueue(fromAre)
	}
	e.holdLocked = !e.cfg.InfiniteHold
	e.stats.Holds++
	e.duoIncrement("hold", 1)
	e.duoIncrement("holdconsecutive", 1)
	e.duoNix("singlesonly", 0)
	e.duoNix("nohold", 0)
	e.duoNix("combonohold", 0)
	return true
}

func (e *Engine) flushTank() {
	if !e.tankPending {
		return
	}
	e.tankPending = false
	e.tankNow()
}

// zenithSpinClear counts a mini rotation as a spin, like the client.
func zenithSpinClear(spin SpinType) bool {
	return spin != SpinNone && spin != ""
}

// clampAttack floors the attack after the special bonus; a zero cap disables it.
func clampAttack(attack, cap int) int {
	if cap <= 0 {
		return attack
	}
	return int(math.Floor(math.Min(float64(cap), float64(attack))))
}

type pendingGarbageLine struct {
	due    int64
	size   int
	column int
	holes  []int
}

// tankNow inserts instant rows and schedules delayed rows garbageare*(n+1) out.
func (e *Engine) tankNow() {
	if !e.cfg.HasGarbage {
		return
	}
	tanked := e.garbage.tank(int64(e.frame), e.garbageCap.get(), e.placeGarbageRow)
	if len(tanked) == 0 {
		return
	}
	if e.cfg.GarbageEntry == "delayed" {
		for i, g := range tanked {
			e.delayedLines = append(e.delayedLines, pendingGarbageLine{
				due:    int64(e.frame) + int64(e.garbageARE*(i+1)),
				size:   g.size,
				column: g.column,
				holes:  g.holes,
			})
		}
		e.lastReceivedCount += len(tanked)
	} else if e.cfg.GarbageEntry == "continuous" {
		for _, g := range tanked {
			e.areLines = append(e.areLines, pendingGarbageLine{size: g.size, column: g.column, holes: g.holes})
		}
		if until := int64(e.frame) + int64(e.garbageARE); until > e.areLockedUntil {
			e.areLockedUntil = until
		}
		e.lastReceivedCount += len(tanked)
	} else if !e.dead {
		e.lastReceivedCount += len(tanked)
	}
	instant := len(tanked)
	if e.cfg.GarbageEntry == "delayed" || e.cfg.GarbageEntry == "continuous" {
		instant = 0
	}
	e.cancelStreak = maxInt(0, e.cancelStreak-3*instant)
	e.stampStalePieces()
	e.duoIncrement("tank", len(tanked))
}

// cancelQueuedRows drains tanked rows before pending damage, so a clear
// cancels them first.
func (e *Engine) fightLines(events []int) ([]int, int) {
	if e.cfg.GarbageBlocking == "none" {
		return events, 0
	}
	remain := events[:0]
	canceled := 0
	for _, g := range events {
		if g <= 0 {
			continue
		}
		budget := g + e.garbage.cancelBonus(g, e.stats.Pieces)
		var fromAre int
		budget, fromAre = e.cancelQueuedRows(budget)
		removed, _ := e.garbage.cancelUnits(int64(e.frame), budget)
		total := fromAre + removed
		canceled += total
		if total > 0 {
			award := total
			if e.cfg.ZenithExpert || e.cfg.ZenithMod == "volatile_reversed" || e.cfg.ZenithMod == "duo_reversed" {
				award = 0
			}
			e.zenithAwardLines(award, false)
		}
		if total > 0 {
			e.duoIncrement("cancel", total)
			e.duoNix("nocancel", 0)
			e.zenith.lastCancel = int64(e.frame)
		}
		e.cancelStreak += total
		sent := g - total
		if sent > 0 {
			e.garbage.sent += sent
			remain = append(remain, sent)
		}
	}
	return remain, canceled
}

func (e *Engine) cancelQueuedRows(amount int) (int, int) {
	consumed := 0
	for amount > 0 && len(e.areLines) > 0 {
		e.areLines = e.areLines[1:]
		amount--
		consumed++
	}
	return amount, consumed
}

func (e *Engine) placeGarbageRow(row outgoingGarbage) bool {
	e.enterGarbageLine(row.size, row.column, row.holes, false)
	return !e.dead
}

func (e *Engine) enterGarbageLine(size, column int, holes []int, shove bool) {
	if e.dead {
		return
	}
	e.lastWasAttack = true
	if e.board.topRowFull() {
		e.lose(e.topoutReason("garbagesmash"))
		return
	}
	if holes == nil {
		holes = e.garbage.rowHoles(column, size)
	}
	e.board.insertGarbage(1, holes, e.cfg.UseBombs, "aboveUnclearable")
	if shove {
		e.cancelStreak = maxInt(0, e.cancelStreak-3)
		e.stampStalePieces()
		e.pushUpFallingIfNeeded()
	}
}

func (e *Engine) pushUnclearableLine() {
	if e.dead {
		return
	}
	e.lastWasAttack = true
	e.board.pushPermaGarbage(nil)
	e.pushUpFallingIfNeeded()
}

func (e *Engine) pushUpFallingIfNeeded() {
	p := e.falling
	if p == nil || e.dead || e.spawnDelay > 0 {
		return
	}
	if e.board.legal(p.absolute()) {
		return
	}
	if !e.board.legal(p.absoluteAt(p.x, p.y+1, p.rotation)) {
		e.lose(e.topoutReason("topout"))
		return
	}
	p.y += 1
}

// processGarbageARE lets one continuous row rise and locks the queue for
// garbageare frames.
func (e *Engine) processGarbageARE() {
	if e.dead || e.paused {
		return
	}
	now := int64(e.frame)

	for len(e.delayedLines) > 0 && e.delayedLines[0].due <= now {
		line := e.delayedLines[0]
		e.delayedLines = e.delayedLines[1:]
		e.enterGarbageLine(line.size, line.column, line.holes, true)
		if e.dead {
			return
		}
	}
	if len(e.areLines) > 0 && now >= e.areLockedUntil {
		line := e.areLines[0]
		e.areLines = e.areLines[1:]
		e.enterGarbageLine(line.size, line.column, line.holes, true)
		if e.dead {
			return
		}
		e.duoIncrement("tank", 1)
		e.areLockedUntil = now + int64(e.garbageARE)
	}
}

func (e *Engine) processPausedGarbage() {
	now := int64(e.frame)
	for len(e.delayedLines) > 0 && e.delayedLines[0].due <= now {
		line := e.delayedLines[0]
		e.delayedLines = e.delayedLines[1:]
		e.board.insertGarbage(1, e.garbage.rowHoles(line.column, line.size), e.cfg.UseBombs, "aboveUnclearable")
	}
}

func (e *Engine) lose(reason string) {
	if e.dead || e.paused {
		return
	}
	if e.duoActive() {
		e.duoIncapacitateSelf()
		return
	}
	e.die(reason)
}

func (e *Engine) die(reason string) {
	e.dead = true
	e.deadFrame = e.frame
	e.deathReason = reason
	e.reviveIfStocked()
}

func b2bIncrement(lines int, spin SpinType, allClear bool, cfg Config) int {
	inc := 0
	if lines >= 4 || (lines > 0 && zenithSpinClear(spin)) {
		inc++
	}
	if allClear {
		inc += cfg.AllClearB2B
	}
	if allClear && !cfg.AllClearB2BDupes {
		if reduced := inc - cfg.AllClearB2B; reduced > cfg.AllClearB2B {
			inc = reduced
		} else {
			inc = cfg.AllClearB2B
		}
	}
	return inc
}

func (e *Engine) updateB2B(lines int, spin SpinType, allClear bool) (int, bool) {
	inc := b2bIncrement(lines, spin, allClear, e.cfg)
	if e.cfg.AllClearCharges && allClear {
		if charged := e.cfg.B2BChargeAt + 1 - e.stats.B2B; charged > inc {
			inc = charged
		}
	}
	if e.cfg.Zenith && e.cfg.ZenithMod == "allspin_reversed" && lines == 0 && zenithSpinClear(spin) && e.stats.B2B > e.b2bAt {
		inc++
	}
	if e.cfg.Zenith && e.cfg.ZenithMod == "doublehole_reversed" {
		inc = 0
	}
	if inc > 0 {
		e.stats.B2B += inc
		return inc, false
	}
	if lines > 0 {
		e.stats.B2B = 0
		return inc, true
	}
	return 0, false
}

func (e *Engine) flatILineBonus(p piece) int {
	if p.symbol != MinoI || p.rotation%2 != 1 {
		return 0
	}
	blocks := p.blocks()
	column := -1
	top := -1
	bottom := -1
	for _, b := range blocks {
		x := p.x + b[0]
		if column == -1 {
			column = x
		}
		y := int(math.Floor(p.y)) - b[1]
		if top == -1 || y > top {
			top = y
		}
		if bottom == -1 || y < bottom {
			bottom = y
		}
	}
	if column < 0 || column >= e.board.width || top-bottom != 3 || bottom < 0 {
		return 0
	}
	checked := column
	switch checked {
	case 0:
		checked = 1
	case 1:
		checked = 0
	case e.board.width - 2:
		checked = e.board.width - 1
	case e.board.width - 1:
		checked = e.board.width - 2
	}
	if checked < 0 || checked >= e.board.width || checked == column {
		return 0
	}
	filled := 0
	for y := bottom; y <= top; y++ {
		if y >= e.board.fullHeight() {
			return 0
		}
		tile := e.board.state[y][checked]
		if tile != nil && tile.mino == MinoI {
			filled++
		}
	}
	if filled == 4 {
		return 3
	}
	return 0
}

func (e *Engine) adjustCancelStreak(lines int, p piece, allClear bool) {
	if lines == 0 {
		e.cancelStreak += e.flatILineBonus(p)
	}
	spin := e.lastSpin != SpinNone && e.lastSpin != ""
	if lines > 0 && spin && p.symbol == MinoI {
		e.cancelStreak = maxInt(0, e.cancelStreak-2)
		e.stampStalePieces()
	}
	if lines > 0 && spin && (p.symbol == MinoL || p.symbol == MinoJ) {
		var overflow bool
		e.zenith.ljCols, overflow = pushSicknessBucket(e.zenith.ljCols, p.x)
		if overflow {
			e.cancelStreak = maxInt(0, e.cancelStreak-2)
			e.stampStalePieces()
		}
	}
	if lines > 0 && spin && (p.symbol == MinoS || p.symbol == MinoZ) {
		var overflow bool
		e.zenith.szCols, overflow = pushSicknessBucket(e.zenith.szCols, p.x)
		if overflow {
			e.cancelStreak = maxInt(0, e.cancelStreak-2)
			e.stampStalePieces()
		}
		seen := 0
		for _, symbol := range e.zenith.szSick {
			if symbol == p.symbol {
				seen++
			}
		}
		if seen >= 5 {
			e.cancelStreak += 2
		}
		e.zenith.szSick = append(e.zenith.szSick, p.symbol)
		if len(e.zenith.szSick) > 6 {
			e.zenith.szSick = e.zenith.szSick[1:]
		}
	}
	if lines == 4 {
		e.cancelStreak = maxInt(0, e.cancelStreak-3)
		e.stampStalePieces()
		column := p.x + ShapeDX(p.symbol)
		if p.rotation == 1 {
			column++
		}
		var overflow bool
		e.zenith.quadCols, overflow = pushSicknessBucket(e.zenith.quadCols, column)
		if overflow {
			e.cancelStreak = maxInt(0, e.cancelStreak-4)
			e.stampStalePieces()
		}
	}
	if allClear {
		e.cancelStreak += 3
	}
}

func pushSicknessBucket(bucket []int, column int) ([]int, bool) {
	for i, seen := range bucket {
		if seen == column {
			bucket = append(bucket[:i], bucket[i+1:]...)
			break
		}
	}
	bucket = append(bucket, column)
	if len(bucket) > 2 {
		return bucket[1:], true
	}
	return bucket, false
}

func (e *Engine) noteLockedPiece() {
	e.zenith.stalePieces++
	if e.zenith.stalePieces == 75 {
		e.cancelStreak += 5
	}
}

func (e *Engine) stampStalePieces() {
	e.zenith.staleTime = int64(e.frame)
	e.zenith.stalePieces = 0
}

// allSpinClear pushes the wound rows and wears the existing timers down.
func (e *Engine) allSpinClear(lines int, symbol Mino) {
	spin := "none"
	switch e.lastSpin {
	case SpinMini:
		spin = "mini"
	case SpinNormal:
		spin = "spin"
	}
	if !e.cfg.ZenithAllSpin || (lines == 0 && spin == "none") {
		return
	}
	e.lastClearWasDupe = false
	if e.cfg.ZenithMod == "allspin_reversed" {
		e.lastClearWasDupe = (e.lastClearSpin == "none" && spin == "none") ||
			(e.lastClearCount == lines && e.lastClearSpin != "none" && spin != "none")
	} else {
		e.lastClearWasDupe = e.lastClearCount == lines &&
			((e.lastClearSpin == "none" && spin == "none") ||
				(e.lastClearSpin == spin && e.lastClearPiece == symbol))
	}
	e.lastClearCount = lines
	e.lastClearPiece = symbol
	e.lastClearSpin = spin
	if e.lastClearWasDupe {
		count := 1
		if e.cfg.ZenithMod == "allspin_reversed" {
			count = 20
			e.cfg.Clutch = false
		}
		for i := 0; i < count; i++ {
			column := int(e.garbage.rng.nextFloat() * float64(e.board.width))
			hole := e.board.pushWoundRow(e.garbage.rowHoles(column, e.cfg.GarbageHoleSize))
			if hole != nil {
				e.wounds = append(e.wounds, woundTimer{hole: hole, amt: 5 + e.zenith.floor})
			}
		}
	}
	if lines == 0 || e.lastClearWasDupe {
		return
	}
	for i := range e.wounds {
		e.wounds[i].amt--
	}
}

func (e *Engine) progressWounds() {
	kept := e.wounds[:0]
	for _, wound := range e.wounds {
		if !e.board.hasTile(wound.hole) {
			continue
		}
		if wound.amt <= 0 {
			e.board.resolveWound(wound.hole)
			continue
		}
		kept = append(kept, wound)
	}
	e.wounds = kept
}

func (e *Engine) lock(hard bool) {
	if e.dead {
		return
	}
	p := e.falling

	e.duoLockPrompts(p)
	blocks := p.blocks()
	placed := make([][2]int, len(blocks))
	for i, b := range blocks {
		placed[i] = [2]int{p.x + b[0], p.shape.cellRow(p.y, b[1])}
	}
	lockout := true
	for _, b := range placed {
		if b[1] < e.board.height {
			lockout = false
			break
		}
	}
	e.board.add(p.symbol, placed)
	e.lastLockX = p.x
	e.lastLockY = int(math.Floor(p.y))
	if e.cfg.UseBombs {
		e.board.explodeBombs(placed)
	}
	lines, garbageCleared := e.board.clearLines()
	cleared := lines
	e.noteLockedPiece()
	e.stats.GarbageCleared += garbageCleared
	if garbageCleared > 0 {
		e.cancelStreak = 0
		e.stampStalePieces()
	}
	lines = zenithLines(e.cfg, lines, e.lastSpin)
	if lines > 0 && !e.cfg.ZenithExpert {
		e.zenithAwardLines(minInt(2, lines), false)
	}
	e.lastReceivedCount = 0
	// The client's line-clear animation consumes one random value per cell
	// (RemoveLinesFromStack), which advances the same RNG used for garbage columns.
	if lines > 0 && e.cfg.LineClearARE > 0 {
		for i := 0; i < lines*e.board.width; i++ {
			e.garbage.rng.nextFloat()
		}
	}
	pc := e.board.perfectClear()
	e.allSpinClear(lines, p.symbol)

	btb := e.stats.B2B
	broke := false
	var b2bInc int
	if lines > 0 {
		if e.cfg.ComboTable != "none" {
			e.stats.Combo++
			if e.stats.Combo > e.stats.TopCombo {
				e.stats.TopCombo = e.stats.Combo
			}
		}
	} else {
		e.stats.Combo = 0
		e.stats.ComboPower = 0
	}
	b2bInc, broke = e.updateB2B(lines, e.lastSpin, pc)
	if b2bInc > 0 && e.stats.B2B > e.stats.TopBtb {
		e.stats.TopBtb = e.stats.B2B
	}
	e.duoClearPrompts(p, lines, garbageCleared, b2bInc)
	if lines > 0 || b2bInc > 0 {
		if e.stats.B2B <= 1 {
			e.stats.BtbPower = 0
		} else {
			e.stats.BtbPower = e.btbPower()
		}
	}

	if e.trace != nil {
		fmt.Fprintf(e.trace, "L %d %s %d %d %d %v %d\n", e.stats.Pieces, p.symbol, p.x, p.rotation, p.keys, e.flags&flagActionSoftDrop != 0, e.frame)
	}
	e.updateFinesse(p.symbol, p.rotation, p.x, p.keys, e.flags&flagActionSoftDrop != 0)
	e.updateClears(lines, e.lastSpin, pc)
	if lines > 0 {
		e.levelLines(cleared, e.cfg.AbsoluteLines, e.stats.Level)
	}
	e.addClearScore(lines, e.lastSpin, pc, b2bInc)
	e.adjustCancelStreak(lines, *p, pc)

	gSpecialBonus := 0
	if e.cfg.GarbageSpecialBonus && garbageCleared > 0 && (lines >= 4 || zenithSpinClear(e.lastSpin)) {
		gSpecialBonus = 1
	}

	b2bSends := e.cfg.AllClearB2BSends || b2bInc != e.cfg.AllClearB2B || !pc
	multiplier := e.garbageMultiplier.get()
	garbage := damageCalc(lines, e.lastSpin, p.symbol, maxInt(btb, 0), e.stats.B2B, e.stats.Combo, 0, b2bSends, e.cfg)
	gEvents := []int{}
	attack := 0
	offense := 0
	packets := make([]AttackPacket, 0, 4)
	surgeRaw := 0
	allClearRaw := 0
	fight := func(kind AttackKind, g int) []int {
		if g <= 0 {
			return nil
		}
		e.duoIncrement("attack", g)
		offense += g
		var sent []int
		canceled := 0
		if e.cfg.HasGarbage {
			sent, canceled = e.fightLines([]int{g})
		} else {
			sent = []int{g}
		}
		sentTotal := 0
		for _, s := range sent {
			sentTotal += s
			e.zenithAwardLines(s, true)
			e.duoIncrement("send", s)
		}
		packets = append(packets, AttackPacket{Kind: kind, Amount: g, Canceled: canceled, Sent: sentTotal})
		return sent
	}

	surged := 0
	if e.cfg.B2BCharging && broke {
		if btb > e.b2bAt {
			surgeRaw = btb - e.b2bAt + e.cfg.B2BChargeBase
			surged = int(math.Floor(float64(surgeRaw) * multiplier))
			a := int(math.Round(float64(surged) / 3))
			gEvents = append(gEvents, fight(AttackSurge, a)...)
			gEvents = append(gEvents, fight(AttackSurge, a)...)
			gEvents = append(gEvents, fight(AttackSurge, surged-2*a)...)
		}
	}

	attack = e.garbage.round(garbage * multiplier)
	attack += gSpecialBonus
	attack = clampAttack(attack, e.cfg.GarbageAttackCap)
	if e.cfg.ZenithMod == "doublehole_reversed" {
		if e.zenith.blighted {
			attack = e.garbage.round(1.75 * float64(attack))
		}
		if garbageCleared > 0 {
			e.zenith.blighted = true
		} else if e.zenith.blighted && lines > 0 {
			e.zenith.blighted = false
			attack++
		} else {
			attack = 0
		}
	}
	if e.cfg.Zenith && e.cfg.ZenithMod == "allspin_reversed" && zenithSpinClear(e.lastSpin) && e.stats.B2B-1 > e.b2bAt {
		attack++
	}
	if attack > 0 {
		gEvents = append(gEvents, fight(AttackNormal, attack)...)
	}
	if e.stats.Combo > 2 {
		e.stats.ComboPower = minInt(maxInt(e.stats.ComboPower, attack), 7)
	}

	if pc && e.cfg.AllClear {
		allClearRaw = e.cfg.AllClearGarbage
		gEvents = append(gEvents, fight(AttackAllClear, e.garbage.round(float64(allClearRaw)*multiplier))...)
	}

	if lines > 0 {
		e.lastWasClear = true
	} else {
		e.lastWasClear = false
	}
	nextWillTank := nextWillTankState(e.cfg, lines, attack)
	spawnARE := e.cfg.ARE
	if lines > 0 {
		spawnARE = e.cfg.LineClearARE
	}
	if !nextWillTank {
		if until := int64(e.frame) + int64(e.garbageAREBump); until > e.areLockedUntil {
			e.areLockedUntil = until
		}
	}
	if nextWillTank && !(spawnARE > 0 && e.cfg.GarbageEntry == "instant") {
		e.tankNow()
		nextWillTank = false
	}
	e.tankPending = nextWillTank
	if e.cfg.ZenithMod == "doublehole_reversed" {
		for n := 4 - e.board.countGarbageLinesNoPerma(); n > 0; n-- {
			column := int(e.garbage.rng.nextFloat() * float64(e.board.width))
			e.board.insertGarbage(1, e.garbage.rowHoles(column, e.cfg.GarbageHoleSize), e.cfg.UseBombs, "aboveUnclearable")
		}
	}
	if e.cfg.GarbageEntry == "delayed" {
		if gated := e.lastReceivedCount * e.garbageARE; gated > spawnARE {
			spawnARE = gated
		}
	}
	if lockout && !e.cfg.NoLockout && (lines == 0 || !e.cfg.Clutch) {
		e.lose(e.topoutReason("topout"))
	} else {
		delay := spawnARE
		fromAre := delay > 0
		if (hard || e.inSubframe) && delay > 0 {
			delay--
		}
		if delay > 0 {
			e.spawnDelay = delay
			e.areIssued = int64(e.frame)
			e.falling = nil
		} else {
			e.flushTank()
			e.spawnFromQueue(fromAre)
		}
	}
	event := AttackEvent{
		Frame:       e.eventFrame,
		Piece:       p.symbol,
		Lines:       cleared,
		Spin:        e.lastSpin,
		B2BBefore:   btb,
		B2BAfter:    e.stats.B2B,
		Combo:       e.stats.Combo,
		Multiplier:  multiplier,
		NormalRaw:   garbage,
		Special:     gSpecialBonus,
		SurgeRaw:    surgeRaw,
		AllClearRaw: allClearRaw,
		Packets:     packets,
	}
	e.lastSpin = SpinNone
	e.stats.Pieces++
	e.igeh.originX = min(max(e.lastLockX, 0), e.board.width-1)
	e.igeh.originY = min(max(e.board.height+e.board.buffer-1-e.lastLockY, 0), e.board.fullHeight()-1)
	if e.cfg.HasGarbage {
		for _, g := range gEvents {
			e.igeh.send(g)
		}
	}
	e.stats.Lines += cleared

	sent := 0
	for _, g := range gEvents {
		sent += g
	}
	if e.cfg.HasGarbage {
		e.stats.GarbageSent += sent
		e.stats.GarbageAttack += offense
		if e.attackSink != nil && len(packets) > 0 {
			e.attackSink(event)
		}
	}
}

// nextWillTankState holds queued garbage until after the ARE only under combo blocking.
func nextWillTankState(cfg Config, lines, attack int) bool {
	if cfg.GarbageBlocking == "combo blocking" {
		return lines == 0 && attack == 0
	}
	return true
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// reviveIfStocked converts a death into the client's stock revive pause. The
// board is destroyed and play resumes after 90 frozen frames.
func (e *Engine) reviveIfStocked() {
	if e.cfg.InfiniteStock || e.stock > 0 {
		e.dead = false
		e.paused = true
		e.pauseFrames = 89
		if int64(e.frame) == e.tickFrame {
			e.pauseFrames = 90
		}
	}
}

func (e *Engine) revive() {
	if !e.cfg.InfiniteStock {
		e.stock--
	}
	e.paused = false
	e.pauseFrames = 0
	if e.cfg.Zenith {
		e.glock = 360
	}
	e.deathReason = ""
	e.lastWasAttack = false
	e.board.destroy()
	e.garbage.clear()
	e.stats.Combo = 0
	e.stats.B2B = 0
	e.held = ""
	e.hasHeld = false
	e.holdLocked = false
	e.lastWasClear = false
	e.ihsFlag = !e.ihsFlag
	e.input = struct {
		lHeld, rHeld bool
		lDAS, rDAS   float64
		lARR, rARR   float64
		lastShift    int
		keys         inputKeys
	}{lastShift: -1}
	e.nextPiece()
}

func (e *Engine) pumpGarbage() {
	e.garbage.pump(int64(e.frame))
}

// pumpGarbageIssuedAfter advances only the hits queued after the ending ARE.
func (e *Engine) pumpGarbageIssuedAfter(after int64) {
	e.garbage.pumpIssuedAfter(int64(e.frame), after)
}

func (e *Engine) drainGarbage() {
	drained, received := e.garbage.drainHesitated(int64(e.frame))
	e.stats.GarbageReceive += received
	if !e.cfg.Zenith {
		return
	}
	threshold := e.garbage.explodeThreshold()
	for _, item := range drained {
		if item.amount <= 0 || item.amount >= threshold {
			continue
		}
		e.zenithAwardPacket(item)
	}
}

func (e *Engine) explodeGarbage() {
	for _, item := range e.garbage.processExplode(int64(e.frame)) {
		e.stats.GarbageReceive += item.amount
		if !e.cfg.Zenith || item.cid != 0 {
			continue
		}
		e.zenithAwardPacket(item)
	}
}

func (e *Engine) zenithAwardPacket(item incomingGarbage) {
	award := item.amount
	if e.cfg.ZenithMod == "volatile_reversed" {
		award = item.amount / 3
	}
	e.zenithAwardHasBeenAttacked(award)
}
