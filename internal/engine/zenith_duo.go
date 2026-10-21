package engine

import "math"

// revivePrompt is one zenith revive objective; only the first of the chain is unlocked.
type revivePrompt struct {
	id        string
	rank      string
	label     string
	labelType int
	count     int
	target    int
	complete  bool
	locked    bool
	stunned   bool
}

func (e *Engine) duoPromptWasMoved() bool {
	return e.flags&flagActionMove != 0
}

func (e *Engine) duoLockPrompts(p *piece) {
	if !e.duoPromptsActive() {
		return
	}
	moved := e.duoPromptWasMoved()
	e.duoIncrement("pieces", 1)
	e.duoIncrement("nohold", 1)
	if moved {
		e.duoNix("spam", 0)
	} else {
		e.duoIncrement("spam", 1)
	}
	if e.flags&flagActionSoftDrop != 0 {
		e.duoIncrement("softdrop", 1)
	}
	if e.flags&(flagRotation180|flagRotationRight) != 0 {
		e.duoNix("norotateclockwise", 0)
	} else {
		e.duoIncrement("norotateclockwise", 1)
	}
	if p.symbol == MinoO {
		e.duoIncrement("placeoconsecutive", 1)
	} else {
		e.duoNix("placeoconsecutive", 0)
	}
	if e.input.keys.hold && moved {
		e.duoIncrement("holddas", 1)
	}
	if p.symbol == MinoT && p.rotation == 0 {
		e.duoIncrement("tnorotate", 1)
	} else {
		e.duoNix("tnorotate", 0)
	}
	e.zenith.lastPieceTime = int64(e.frame)
	e.duoNix("idle", 0)
	if p.symbol == MinoO && p.x == 0 {
		e.duoIncrement("columnopiece", 1)
	}
}

func (e *Engine) duoClearPrompts(p *piece, lines, garbageCleared, b2bInc int) {
	if !e.duoPromptsActive() {
		return
	}
	realSpin := e.lastSpin == SpinNormal
	miniSpin := e.lastSpin == SpinMini
	spin := realSpin || (p.symbol != MinoT && miniSpin)
	moved := e.duoPromptWasMoved()
	if lines > 0 {
		if e.cfg.ComboTable != "none" {
			e.duoBump("combo", e.stats.Combo-1)
			if e.stats.Combo > 1 {
				e.duoIncrement("combonohold", 1)
			}
		}
		if lines == 2 {
			if e.zenith.lastDoublePiece == p.symbol {
				e.duoIncrement("doublespiece", 1)
			} else {
				e.duoNix("doublespiece", 0)
			}
			e.zenith.lastDoublePiece = p.symbol
		}
		e.duoIncrement("lines", lines)
		if p.symbol == MinoO {
			e.duoIncrement("oclear", lines)
		}
		if e.hasHeld && e.held == MinoI {
			e.duoIncrement("iholdlines", lines)
		}
		e.duoNix("noclear", 0)
		if lines == 1 {
			if e.stats.Combo == 1 {
				e.duoIncrement("singlenocombo", 1)
			} else {
				e.duoNix("singlenocombo", 0)
			}
		}
		if p.symbol == MinoT || p.symbol == MinoI {
			e.duoNix("linesnoti", 0)
		} else {
			e.duoIncrement("linesnoti", lines)
		}
		if spin {
			switch p.symbol {
			case MinoS, MinoZ:
				e.duoIncrement("szspin", 1)
			case MinoL, MinoJ:
				e.duoIncrement("ljspin", 1)
			}
			if !containsString(e.zenith.spinBuckets, string(p.symbol)) {
				e.zenith.spinBuckets = append(e.zenith.spinBuckets, string(p.symbol))
				e.duoIncrement("spinbuckets", 1)
			}
		}
		if lines == 1 {
			e.duoIncrement("singlesonly", 1)
		} else {
			e.duoNix("singlesonly", 0)
		}
	} else {
		e.duoNix("combo", 0)
		e.duoIncrement("noclear", 1)
		e.duoNix("combonohold", 0)
		e.duoNix("combospin", 0)
	}
	switch lines {
	case 0:
		if spin {
			e.duoIncrement("noclearspin", 1)
		}
	case 1:
		if realSpin && p.symbol == MinoT {
			e.duoIncrement("tspinsingle", 1)
		}
		if p.symbol == MinoI && p.rotation%2 == 0 {
			e.duoIncrement("iflat", 1)
		}
		if p.symbol == MinoI && !moved {
			e.duoIncrement("iclearspam", 1)
		}
		if p.symbol == MinoO {
			e.duoIncrement("osingle", 1)
		}
	case 2:
		if miniSpin && p.symbol == MinoT {
			e.duoIncrement("tspindoublemini", 1)
		}
		if realSpin && p.symbol == MinoT {
			e.duoIncrement("tspindouble", 1)
			if p.x == 0 || p.x == 9 {
				e.duoIncrement("tspindtcolumn", 1)
			}
			if p.rotation == 0 {
				e.duoIncrement("tspindoubleup", 1)
			}
			if e.stats.Combo > 2 {
				e.duoIncrement("tspincombo", 1)
			}
		}
		e.duoIncrement("double", 1)
		if p.symbol == MinoO {
			e.duoIncrement("odouble", 1)
		}
		if p.symbol == MinoZ {
			e.duoIncrement("zdouble", 1)
			e.duoIncrement("szdouble", 1)
		}
		if p.symbol == MinoS {
			e.duoIncrement("sdouble", 1)
			e.duoIncrement("szdouble", 1)
		}
		if spin && p.symbol == MinoI {
			e.duoIncrement("ispindouble", 1)
		}
		if p.symbol == MinoO && !moved {
			e.duoIncrement("oclearspam", 1)
		}
	case 3:
		e.duoIncrement("triple", 1)
		if p.symbol == MinoJ {
			e.duoIncrement("jtriple", 1)
			e.duoIncrement("ljtriple", 1)
		}
		if p.symbol == MinoL {
			e.duoIncrement("ltriple", 1)
			e.duoIncrement("ljtriple", 1)
		}
		if spin && (p.symbol == MinoL || p.symbol == MinoJ) {
			e.duoIncrement("ljspintriple", 1)
		}
		if spin && (p.symbol == MinoS || p.symbol == MinoZ) {
			e.duoIncrement("szspintriple", 1)
		}
	case 4:
		e.duoIncrement("quad", 1)
		column := p.x + ShapeDX(p.symbol)
		if p.rotation == 1 {
			column++
		}
		if !containsInt(e.zenith.quadBuckets, column) {
			e.zenith.quadBuckets = append(e.zenith.quadBuckets, column)
			e.duoIncrement("quadbuckets", 1)
		}
		if int(math.Floor(p.y))+2 < e.board.height+e.board.buffer-e.board.height/2 {
			e.duoIncrement("upperhalfquad", 1)
		}
	}
	if b2bInc > 0 {
		e.duoBump("b2b", e.stats.B2B-1)
	}
	if garbageCleared > 0 {
		if (p.symbol == MinoL || p.symbol == MinoJ) && zenithSpinClear(e.lastSpin) {
			e.duoIncrement("ljgarbage", garbageCleared)
		}
		if (p.symbol == MinoS || p.symbol == MinoZ) && zenithSpinClear(e.lastSpin) {
			e.duoIncrement("szgarbage", garbageCleared)
		}
		e.duoIncrement("garbageclear", garbageCleared)
	}
}

func containsString(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}

func containsInt(list []int, want int) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}

func (e *Engine) duoActive() bool {
	return e.cfg.Zenith && e.cfg.ZenithDuo
}

func (e *Engine) duoPromptsActive() bool {
	return e.duoActive() && e.zenith.allyIncapacitated
}

func (e *Engine) hasZenithMod(mod string) bool {
	for _, m := range e.cfg.ZenithMods {
		if m == mod {
			return true
		}
	}
	return e.cfg.ZenithMod == mod
}

func (e *Engine) shuffleReviveSpecs(specs []revivePromptSpec) {
	for n := len(specs) - 1; n > 0; n-- {
		t := int(math.Floor(e.garbage.rng.nextFloat() * float64(n+1)))
		specs[n], specs[t] = specs[t], specs[n]
	}
}

func (e *Engine) revivePromptList() []revivePromptSpec {
	index := len(zenithReviveDecks) - 1
	if want := e.zenith.floor + e.zenith.reviveLevel; want < index {
		index = want
	}
	deck := zenithReviveDecks[index]
	pool := make([]revivePromptSpec, 0, len(zenithRevivePrompts))
	for _, spec := range zenithRevivePrompts {
		filtered := false
		for _, mod := range spec.Mods {
			if e.hasZenithMod(mod) {
				filtered = true
				break
			}
		}
		if !filtered && deck.count(spec.Rank) > 0 {
			pool = append(pool, spec)
		}
	}
	e.shuffleReviveSpecs(pool)
	counts := map[string]int{"F": deck.F, "E": deck.E, "D": deck.D, "C": deck.C, "B": deck.B, "A": deck.A}
	seen := map[string]bool{}
	out := make([]revivePromptSpec, 0, len(pool))
	for _, spec := range pool {
		if counts[spec.Rank] > 0 && !seen[spec.ID] {
			counts[spec.Rank]--
			seen[spec.ID] = true
			out = append(out, spec)
		}
	}
	if deck.Order != nil {
		rest := out
		out = make([]revivePromptSpec, 0, len(rest))
		for _, rank := range deck.Order {
			for i, spec := range rest {
				if spec.Rank == rank {
					out = append(out, spec)
					rest = append(rest[:i], rest[i+1:]...)
					break
				}
			}
		}
	}
	return out
}

func (e *Engine) duoIncapacitateSelf() {
	if e.zenith.allyIncapacitated {
		e.duoGameOver("garbagesmash")
		return
	}
	e.zenith.incapacitated = true
	e.zenith.aloneSince = int64(e.frame)
	e.paused = true
	e.duoPause = true
	e.pauseFrames = 0
	e.falling = nil
	e.duoBlackoutBoard()
}

// duoBlackoutBoard burns one garbage-RNG draw per filled cell.
func (e *Engine) duoBlackoutBoard() {
	for y := range e.board.state {
		for x := range e.board.state[y] {
			if e.board.state[y][x] == nil {
				continue
			}
			e.garbage.rng.nextFloat()
			e.board.state[y][x] = &tile{mino: MinoGarbage}
		}
	}
}

func (e *Engine) duoIncapacitateOther() {
	if e.zenith.incapacitated {
		e.duoGameOver("garbagesmash")
		return
	}
	e.zenith.allyIncapacitated = true
	e.zenith.aloneSince = int64(e.frame)
	e.zenith.revivePrompts = nil
	e.zenith.promptStartTime = int64(e.frame)
	e.zenith.quadBuckets = nil
	e.zenith.spinBuckets = nil
	specs := e.revivePromptList()
	if e.zenith.noRevive {
		specs = []revivePromptSpec{{Rank: "X", ID: "ospinconsecutive", Target: 2, Label: "Clear two O-Spin Mini\nDoubles consecutively", LabelType: 5}}
	}
	for _, spec := range specs {
		e.zenith.revivePrompts = append(e.zenith.revivePrompts, revivePrompt{
			id:        spec.ID,
			rank:      spec.Rank,
			label:     spec.Label,
			labelType: spec.LabelType,
			target:    spec.Target,
			locked:    len(e.zenith.revivePrompts) >= 1,
		})
	}
}

func (e *Engine) duoGameOver(reason string) {
	e.dead = true
	e.deadFrame = e.frame
	e.deathReason = reason
}

func (e *Engine) duoReviveSelf() {
	e.zenith.incapacitated = false
	e.zenith.reviveSelfAt = int64(e.frame) + 12
}

func (e *Engine) duoReviveSelfFinish() {
	e.zenith.revivePrompts = nil
	e.glock = 360
	e.paused = false
	e.duoPause = false
	e.zenith.revivesTotal++
	e.zenith.reviveLevel += zenithReviveLevelIncrease[minInt(e.zenith.floor, len(zenithReviveLevelIncrease)-1)]
	e.zenith.revivesMaxOfBoth = maxInt(e.zenith.revives, e.zenith.revivesTotal-e.zenith.revives)
	e.board.destroy()
	e.garbage.clear()
	e.garbage.lastTankTime = int64(e.frame)
	e.cancelStreak = 0
	e.zenith.staleTime = int64(e.frame)
	e.zenith.stalePieces = 0
	e.held = ""
	e.hasHeld = false
	e.holdLocked = false
	e.ihsFlag = !e.ihsFlag
	e.irsPending = 0
	e.ihsPending = false
	e.stats.Combo = 0
	e.stats.ComboPower = 0
	e.stats.BtbPower = 0
	e.stats.B2B = 0
	e.queue.pieces = nil
	e.queue.repopulate()
	e.nextPiece()
	if rows := e.duoReviveFatigueRows(); rows > 0 {
		for i := 0; i < rows; i++ {
			e.board.pushPermaGarbage(nil)
		}
		e.lastWasAttack = true
	}
}

func (e *Engine) duoReviveFatigueRows() int {
	frame := int64(e.frame)
	thresholds := []int64{28800, 28830, 36000, 36030, 36060, 43200, 43230, 43260, 43310, 43360}
	if containsString(e.cfg.ZenithMods, "duo_reversed") {
		thresholds = []int64{19800, 19830, 19860, 19910, 37800, 37830, 37860, 37910, 37960, 38020, 38080, 38150, 38220, 38300, 38380, 38450}
	}
	rows := 0
	for _, threshold := range thresholds {
		if frame > threshold {
			rows++
		}
	}
	return rows
}

func (e *Engine) duoReviveOther() {
	e.zenith.allyIncapacitated = false
	e.zenith.revives++
	e.zenith.revivesTotal++
	e.zenith.revivesMaxOfBoth = maxInt(e.zenith.revives, e.zenith.revivesTotal-e.zenith.revives)
	e.zenith.reviveLevel += zenithReviveLevelIncrease[minInt(e.zenith.floor, len(zenithReviveLevelIncrease)-1)]
}

func (e *Engine) processDuoWaits() {
	if !e.duoActive() {
		return
	}
	frame := int64(e.frame)
	if e.zenith.reviveOtherAt >= 0 && e.zenith.reviveOtherAt == frame {
		e.zenith.reviveOtherAt = -1
		e.duoReviveOther()
	}
	if e.zenith.reviveSelfAt >= 0 && e.zenith.reviveSelfAt == frame {
		e.zenith.reviveSelfAt = -1
		e.duoReviveSelfFinish()
	}
}

func (e *Engine) findPrompt(id string) *revivePrompt {
	for i := range e.zenith.revivePrompts {
		p := &e.zenith.revivePrompts[i]
		if p.id == id && !p.complete && !p.locked && !p.stunned {
			return p
		}
	}
	return nil
}

func (e *Engine) duoIncrement(id string, amount int) {
	if !e.duoPromptsActive() || amount <= 0 {
		return
	}
	p := e.findPrompt(id)
	if p == nil {
		return
	}
	p.count = minInt(p.count+amount, p.target)
	if p.count == p.target {
		p.complete = true
		e.checkPromptCompletion()
	}
}

func (e *Engine) duoBump(id string, amount int) {
	if !e.duoPromptsActive() || amount <= 0 {
		return
	}
	for i := range e.zenith.revivePrompts {
		p := &e.zenith.revivePrompts[i]
		if p.id != id || p.complete || p.locked || p.stunned || amount <= p.count {
			continue
		}
		p.count = minInt(amount, p.target)
		if p.count == p.target {
			p.complete = true
			e.checkPromptCompletion()
		}
		return
	}
}

func (e *Engine) duoNix(id string, amount int) {
	if !e.duoPromptsActive() {
		return
	}
	for i := range e.zenith.revivePrompts {
		p := &e.zenith.revivePrompts[i]
		if p.id != id || p.complete || p.locked || p.stunned || (p.count == 0 && amount == 0) {
			continue
		}
		if amount > p.count {
			e.duoIncrement(id, amount-p.count)
		} else {
			p.count = amount
		}
		return
	}
}

// checkPromptCompletion revives the ally when every objective completes.
func (e *Engine) checkPromptCompletion() {
	if !e.duoPromptsActive() {
		return
	}
	all := true
	for i := range e.zenith.revivePrompts {
		if !e.zenith.revivePrompts[i].complete {
			all = false
			break
		}
	}
	if all {
		if e.zenith.altitude > e.zenith.highestRevive {
			e.zenith.highestRevive = e.zenith.altitude
		}
		e.zenith.reviveOtherAt = int64(e.frame) + 12
		return
	}
	for i := range e.zenith.revivePrompts {
		p := &e.zenith.revivePrompts[i]
		if !p.complete && p.locked {
			p.locked = false
			p.stunned = true
			e.zenith.promptStartTime = int64(e.frame)
			e.zenith.quadBuckets = nil
			e.zenith.spinBuckets = nil
			return
		}
	}
}

func (e *Engine) duoClearPromptStuns() {
	for i := range e.zenith.revivePrompts {
		if e.zenith.revivePrompts[i].stunned {
			e.zenith.revivePrompts[i].stunned = false
			e.zenith.quadBuckets = nil
			e.zenith.spinBuckets = nil
		}
	}
}

func (e *Engine) duoTimers() {
	if !e.duoActive() || !e.duoPromptsActive() {
		return
	}
	frame := int64(e.frame)
	top3 := e.board.highestLine() < e.board.buffer+3
	if top3 != e.zenith.hasTop3RowsSince {
		if top3 {
			e.zenith.top3RowsSince = frame
			e.zenith.hasTop3RowsSince = true
		} else {
			e.zenith.hasTop3RowsSince = false
			e.duoNix("top3rows", 0)
		}
	} else if top3 {
		e.duoBump("top3rows", int((frame-maxInt64(e.zenith.promptStartTime, e.zenith.top3RowsSince))/60))
	}
	noGarbage := e.board.countGarbageLinesNoPerma() == 0
	if noGarbage != e.zenith.hasNoGarbageSince {
		if noGarbage {
			e.zenith.noGarbageSince = frame
			e.zenith.hasNoGarbageSince = true
		} else {
			e.zenith.hasNoGarbageSince = false
			e.duoNix("nogarbage", 0)
		}
	} else if noGarbage {
		e.duoBump("nogarbage", int((frame-maxInt64(e.zenith.promptStartTime, e.zenith.noGarbageSince))/60))
	}
	e.duoBump("idle", int((frame-maxInt64(e.zenith.promptStartTime, e.zenith.lastPieceTime))/60))
	e.duoBump("nocancel", int((frame-maxInt64(e.zenith.promptStartTime, e.zenith.lastCancel))/60))
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
