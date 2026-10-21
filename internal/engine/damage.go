package engine

import (
	"math"
	"strings"
)

const (
	dmgSingle           = 0
	dmgDouble           = 1
	dmgTriple           = 2
	dmgQuad             = 4
	dmgPenta            = 5
	dmgTSpinMini        = 0
	dmgTSpin            = 0
	dmgTSpinMiniSingle  = 0
	dmgTSpinSingle      = 2
	dmgTSpinMiniDouble  = 1
	dmgTSpinMiniTriple  = 2
	dmgTSpinDouble      = 4
	dmgTSpinTriple      = 6
	dmgTSpinQuad        = 10
	dmgTSpinPenta       = 12
	dmgB2BBonus         = 1
	dmgB2BBonusLog      = 0.8
	dmgComboMinifier    = 1
	dmgComboMinifierLog = 1.25
	dmgComboBonus       = 0.25
	dmgAllClear         = 10
)

var comboTable = map[string][]int{
	"none":              {0},
	"classic guideline": {0, 1, 1, 2, 2, 3, 3, 4, 4, 4, 5},
	"modern guideline":  {0, 1, 1, 2, 2, 2, 3, 3, 3, 3, 3, 3, 4},
}

func damageCalc(lines int, spin SpinType, piece Mino, prevB2B, newB2B, combo, enemies int, b2bSends bool, cfg Config) float64 {
	if spin == "none" {
		spin = ""
	}
	garbage := 0.0
	switch lines {
	case 0:
		if spin == SpinMini {
			garbage = dmgTSpinMini
		} else if spin == SpinNormal {
			garbage = dmgTSpin
		}
	case 1:
		switch spin {
		case SpinMini:
			garbage = dmgTSpinMiniSingle
		case SpinNormal:
			garbage = dmgTSpinSingle
		default:
			garbage = dmgSingle
			if cfg.Zenith && !cfg.ZenithExpert && !strings.Contains(cfg.ZenithMod, "_reversed") && combo == 1 {
				garbage++
			}
		}
	case 2:
		switch spin {
		case SpinMini:
			garbage = dmgTSpinMiniDouble
		case SpinNormal:
			garbage = dmgTSpinDouble
		default:
			garbage = dmgDouble
		}
	case 3:
		switch spin {
		case SpinMini:
			garbage = dmgTSpinMiniTriple
		case SpinNormal:
			garbage = dmgTSpinTriple
		default:
			garbage = dmgTriple
		}
	case 4:
		if spin != "" {
			garbage = dmgTSpinQuad
		} else {
			garbage = dmgQuad
		}
	case 5:
		if spin != "" {
			garbage = dmgTSpinPenta
		} else {
			garbage = dmgPenta
		}
	default:
		t := lines - 5
		if spin != "" {
			garbage = float64(dmgTSpinPenta + 2*t)
		} else {
			garbage = float64(dmgPenta + t)
		}
	}
	if spin == SpinNormal && cfg.SpinBonuses == "handheld" && piece != MinoT {
		garbage /= 2
	}
	if (lines > 0 || newB2B > prevB2B) && newB2B > 1 && b2bSends {
		chainBase := newB2B - 1
		if cfg.B2BChaining {
			b2bGains := float64(dmgB2BBonus) * (math.Floor(1+math.Log1p(float64(chainBase)*dmgB2BBonusLog)) + func() float64 {
				if chainBase == 1 {
					return 0
				}
				return (1 + math.Mod(math.Log1p(float64(chainBase)*dmgB2BBonusLog), 1)) / 3
			}())
			garbage += b2bGains
		} else {
			linesPerB2B := 1.0
			if cfg.B2BExtras && (lines == 4 || (lines >= 2 && spin != "")) {
				linesPerB2B = 2
			}
			garbage += dmgB2BBonus * linesPerB2B
		}
	}
	if combo > 1 {
		if cfg.ComboTable == "multiplier" {
			garbage *= 1 + dmgComboBonus*float64(combo-1)
			if combo > 2 {
				v := math.Log1p(dmgComboMinifier * float64(combo-1) * dmgComboMinifierLog)
				if v > garbage {
					garbage = v
				}
			}
		} else {
			table := comboTable[cfg.ComboTable]
			if table == nil {
				table = []int{0}
			}
			idx := combo - 2
			if idx < 0 {
				idx = 0
			}
			if idx >= len(table) {
				idx = len(table) - 1
			}
			garbage += float64(table[idx])
		}
	}
	if lines > 0 && cfg.GarbageTargetBonus != "" && cfg.GarbageTargetBonus != "none" {
		bonus := 0
		switch enemies {
		case 0, 1:
		case 2:
			bonus = 1
		case 3:
			bonus = 3
		case 4:
			bonus = 5
		case 5:
			bonus = 7
		default:
			bonus = 9
		}
		if cfg.GarbageTargetBonus == "normal" {
			garbage += float64(bonus)
		}
	}
	return garbage
}
