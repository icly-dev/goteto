package engine

import (
	"math"
	"strconv"
)

const (
	scoreSingle          = 100
	scoreDouble          = 300
	scoreTriple          = 500
	scoreQuad            = 800
	scorePenta           = 1200
	scoreTSpinMini       = 100
	scoreTSpin           = 400
	scoreTSpinMiniSingle = 200
	scoreTSpinSingle     = 800
	scoreTSpinMiniDouble = 400
	scoreTSpinDouble     = 1200
	scoreTSpinMiniTriple = 800
	scoreTSpinTriple     = 1600
	scoreTSpinMiniQuad   = 1600
	scoreTSpinQuad       = 2600
	scoreTSpinPenta      = 3200
	scoreB2BMultiplier   = 1.5
	scoreCombo           = 50
	scoreAllClear        = 3500
	scoreSoftDrop        = 1
	scoreHardDrop        = 2
)

func clearScore(lines int, spin SpinType) float64 {
	normal := spin == SpinNone || spin == ""
	switch lines {
	case 0:
		switch spin {
		case SpinMini:
			return scoreTSpinMini
		case SpinNormal:
			return scoreTSpin
		}
		return 0
	case 1:
		switch spin {
		case SpinMini:
			return scoreTSpinMiniSingle
		case SpinNormal:
			return scoreTSpinSingle
		}
		return scoreSingle
	case 2:
		switch spin {
		case SpinMini:
			return scoreTSpinMiniDouble
		case SpinNormal:
			return scoreTSpinDouble
		}
		return scoreDouble
	case 3:
		switch spin {
		case SpinMini:
			return scoreTSpinMiniTriple
		case SpinNormal:
			return scoreTSpinTriple
		}
		return scoreTriple
	case 4:
		switch spin {
		case SpinMini:
			return scoreTSpinMiniQuad
		case SpinNormal:
			return scoreTSpinQuad
		}
		return scoreQuad
	case 5:
		if normal {
			return scorePenta
		}
		return scoreTSpinPenta
	default:
		extra := float64(lines - 5)
		if normal {
			return scorePenta + 400*extra
		}
		return scoreTSpinPenta + 600*extra
	}
}

type levelConfig struct {
	Levels           bool
	AbsoluteLines    bool
	MasterLevels     bool
	LevelStatic      bool
	StartLevel       int
	LevelSpeed       float64
	LevelStaticSpeed int
	LevelGBase       float64
	LevelGSpeed      float64
}

func levelGravity(level int, gbase, gspeed float64) float64 {
	base := math.Max(1e-9, gbase-float64(level-1)*gspeed)
	return math.Min(math.MaxFloat64/2, 1/(60*math.Pow(base, float64(level-1))))
}

// levelLines applies an absolute level or accumulates cleared lines across levels.
func (e *Engine) levelLines(lines int, absolute bool, absoluteLevel int) {
	lv := e.levelConfig()
	if absolute {
		e.stats.Level = absoluteLevel
		if !lv.Levels {
			return
		}
		e.gravity.value = levelGravity(e.stats.Level, lv.LevelGBase, lv.LevelGSpeed)
		e.stats.LevelLines = 0
		e.stats.LevelLinesNeeded = e.levelLinesNeeded(lv)
		e.applyMasterLevels(lv)
		return
	}
	if !lv.Levels {
		return
	}
	e.stats.LevelLines += lines
	for e.stats.LevelLines >= e.stats.LevelLinesNeeded {
		e.stats.LevelLines -= e.stats.LevelLinesNeeded
		e.stats.Level++
		e.gravity.value = levelGravity(e.stats.Level, lv.LevelGBase, lv.LevelGSpeed)
		e.stats.LevelLinesNeeded = e.levelLinesNeeded(lv)
		e.applyMasterLevels(lv)
	}
}

func (e *Engine) levelLinesNeeded(lv levelConfig) int {
	if lv.LevelStatic {
		return lv.LevelStaticSpeed
	}
	return int(math.Ceil(float64(e.stats.Level) * lv.LevelSpeed * 5))
}

func (e *Engine) applyMasterLevels(lv levelConfig) {
	if !lv.MasterLevels {
		return
	}
	if e.stats.Level > 20 {
		e.cfg.LockTime = 30 - math.Min(25, float64(e.stats.Level-20))
	}
	if e.stats.Level > 45 {
		e.cfg.LockResets = 15 - int(math.Min(10, float64(e.stats.Level-45)))
	}
}

func (e *Engine) levelConfig() levelConfig {
	return levelConfig{
		Levels:           e.cfg.Levels,
		AbsoluteLines:    e.cfg.AbsoluteLines,
		MasterLevels:     e.cfg.MasterLevels,
		LevelStatic:      e.cfg.LevelStatic,
		LevelSpeed:       e.cfg.LevelSpeed,
		LevelStaticSpeed: e.cfg.LevelStaticSpeed,
		LevelGBase:       e.cfg.LevelGBase,
		LevelGSpeed:      e.cfg.LevelGSpeed,
	}
}

func (e *Engine) addClearScore(lines int, spin SpinType, allClear bool, b2bInc int) {
	score := clearScore(lines, spin)
	if (lines > 0 || b2bInc > 0) && e.stats.B2B > 1 && e.b2bScores(allClear, b2bInc) {
		score *= scoreB2BMultiplier
	}
	if e.stats.Combo > 1 {
		score += scoreCombo * float64(e.stats.Combo-1)
	}
	score *= float64(e.stats.Level)
	e.stats.Score += int(math.Round(score))
	if allClear {
		e.stats.Score += int(scoreAllClear * float64(e.stats.Level))
	}
}

func (e *Engine) b2bScores(allClear bool, b2bInc int) bool {
	if !allClear {
		return true
	}
	if e.cfg.AllClearB2BSends {
		return true
	}
	return b2bInc != e.cfg.AllClearB2B
}

func (e *Engine) btbPower() int {
	if !e.cfg.B2BChaining || e.stats.B2B < 2 {
		return e.stats.BtbPower
	}
	bonus := dmgB2BBonus * (math.Floor(1+math.Log1p(float64(e.stats.B2B-1)*dmgB2BBonusLog)) +
		b2bFraction(e.stats.B2B-1))
	power := int(math.Floor(bonus))
	if power > 255 {
		power = 255
	}
	if power > e.stats.BtbPower {
		return power
	}
	return e.stats.BtbPower
}

func b2bFraction(chain int) float64 {
	if chain == 1 {
		return 0
	}
	frac := math.Log1p(float64(chain) * dmgB2BBonusLog)
	return (1 + math.Mod(frac, 1)) / 3
}

// finesseLimit is the perfect press count; a 9 or missing entry means unreachable.
func finesseLimit(symbol Mino, rotation int, x int) int {
	table, ok := data.Finesse[string(symbol)]
	if !ok || rotation < 0 || rotation > 3 {
		return 0
	}
	row, ok := table[strconv.Itoa(rotation)]
	if !ok {
		return 0
	}
	index := x + 1
	if symbol != MinoO {
		index++
	}
	if index < 0 || index >= len(row) {
		return 0
	}
	return row[index]
}

func (e *Engine) updateFinesse(symbol Mino, rotation int, x int, keys int, softdropped bool) {
	faults := 0
	if !softdropped {
		faults = keys - finesseLimit(symbol, rotation, x)
		if faults < 0 {
			faults = 0
		}
	}
	e.stats.Finesse.Faults += faults
	e.stats.Finesse.Combo++
	if faults > 0 {
		e.stats.Finesse.Combo = 0
		return
	}
	e.stats.Finesse.PerfectPieces++
}

func (e *Engine) updateClears(lines int, spin SpinType, allClear bool) {
	if spin != SpinNone && spin != "" {
		e.stats.TSpins++
	}
	switch lines {
	case 1:
		if spin == SpinMini {
			e.stats.Clears.MinitspinSingles++
		} else if spin == SpinNormal {
			e.stats.Clears.TSpinSingles++
		} else {
			e.stats.Clears.Singles++
		}
	case 2:
		if spin == SpinMini {
			e.stats.Clears.MinitspinDoubles++
		} else if spin == SpinNormal {
			e.stats.Clears.TSpinDoubles++
		} else {
			e.stats.Clears.Doubles++
		}
	case 3:
		if spin == SpinMini {
			e.stats.Clears.MinitspinTriples++
		} else if spin == SpinNormal {
			e.stats.Clears.TSpinTriples++
		} else {
			e.stats.Clears.Triples++
		}
	case 4:
		if spin == SpinMini {
			e.stats.Clears.MinitspinQuads++
		} else if spin == SpinNormal {
			e.stats.Clears.TSpinQuads++
		} else {
			e.stats.Clears.Quads++
		}
	case 5:
		if spin != SpinNone && spin != "" {
			e.stats.Clears.TSpinPentas++
		} else {
			e.stats.Clears.Pentas++
		}
	}
	if lines == 0 {
		if spin == SpinMini {
			e.stats.Clears.Minitspins++
		} else if spin == SpinNormal {
			e.stats.Clears.RealTSpins++
		}
	}
	if allClear {
		e.stats.Clears.AllClear++
	}
}

// zenithLines clamps a penta to four lines and an allspin_reversed clear to one.
func zenithLines(cfg Config, lines int, spin SpinType) int {
	if !cfg.Zenith || lines <= 0 {
		return lines
	}
	if lines == 5 {
		lines = 4
	}
	if cfg.ZenithMod == "allspin_reversed" && spin == SpinNone {
		lines = 1
	}
	return lines
}
