// Package sim replays TETR.IO games through the local engine.
package sim

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"time"

	"github.com/icly-dev/goteto/internal/engine"
	"github.com/icly-dev/goteto/internal/replay"
)

type Result struct {
	File       string
	Round      int
	Player     string
	Frames     int
	Dead       bool
	DeadFrame  int
	Stats      engine.Stats
	Reason     string
	WantReason string
	Want       replay.Stats
	Error      string
}

func RunFile(f *replay.File) []Result { return RunFileFilter(f, -1, "") }

func RunFileFilter(f *replay.File, onlyRound int, onlyPlayer string) []Result {
	return RunFileFilterTrace(f, onlyRound, onlyPlayer, nil)
}

func RunFileFilterTrace(f *replay.File, onlyRound int, onlyPlayer string, trace io.Writer) []Result {
	var out []Result
	for ri, round := range f.Replay.Rounds {
		var gameIDs []int64
		for _, p := range round {
			if p.Active {
				gameIDs = append(gameIDs, p.Replay.Options.GameID)
			}
		}
		if onlyRound >= 0 && ri != onlyRound {
			continue
		}
		for _, p := range round {
			if !p.Active || (onlyPlayer != "" && p.Username != onlyPlayer) {
				continue
			}
			res := runPlayer(f, ri, p, gameIDs, trace)
			out = append(out, res)
		}
	}
	return out
}

func runPlayer(f *replay.File, round int, p replay.Player, gameIDs []int64, trace io.Writer) Result {
	res := Result{File: f.Source, Round: round, Player: p.Username, Frames: p.Replay.Frames, WantReason: p.Replay.Results.GameOverReason, Want: p.Replay.Results.Stats}
	defer func() {
		if r := recover(); r != nil {
			res.Error = fmt.Sprint("panic: ", r)
		}
	}()
	sim, err := newPlayerSimulation(f, &p, gameIDs)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	eng := sim.eng
	if trace != nil {
		fmt.Fprintf(trace, "# %s round %d %s\n", f.Source, round, p.Username)
		eng.SetTrace(trace)
	}

	last := sim.last
	for frame := 0; frame <= last; frame++ {
		eng.Tick(sim.inputs[frame])
		// The recorded stats are the ledger: one frame past the death, then frozen.
		if eng.Dead() {
			res.Dead = true
			res.DeadFrame = eng.DeadFrame()
			if frame+1 < last {
				last = frame + 1
			}
		}
	}
	res.Stats = eng.Stats()
	res.Reason = eng.DeathReason()
	return res
}

type playerSimulation struct {
	eng    *engine.Engine
	inputs map[int][]engine.Input
	last   int
}

func newPlayerSimulation(f *replay.File, p *replay.Player, gameIDs []int64) (*playerSimulation, error) {
	cfg, err := ConfigFor(&p.Replay.Options, f.TS)
	if err != nil {
		return nil, err
	}
	cfg.Passthrough = true
	for _, id := range gameIDs {
		if id != p.Replay.Options.GameID {
			cfg.Opponents = append(cfg.Opponents, id)
		}
	}
	inputs := make(map[int][]engine.Input)
	for _, ev := range p.Replay.Events {
		in, ok := EventToInput(ev)
		if !ok {
			continue
		}
		inputs[ev.Frame] = append(inputs[ev.Frame], in)
	}
	return &playerSimulation{eng: engine.New(cfg), inputs: inputs, last: p.Replay.Frames}, nil
}

func EventToInput(ev replay.Event) (engine.Input, bool) {
	switch ev.Type {
	case "keydown", "keyup":
		var k replay.KeyData
		if err := json.Unmarshal(ev.Data, &k); err != nil {
			return engine.Input{}, false
		}
		return engine.Input{Type: ev.Type, Key: k.Key, Subframe: k.Subframe, Hoisted: k.Hoisted}, true
	case "ige":
		var raw struct {
			Type string          `json:"type"`
			Data json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(ev.Data, &raw); err != nil {
			return engine.Input{}, false
		}
		in := engine.Input{Type: "ige", IGE: engine.IGEData{Frame: ev.Frame, Type: raw.Type}}
		var inner struct {
			Type    string  `json:"type"`
			Amount  float64 `json:"amt"`
			Size    int     `json:"size"`
			IID     int     `json:"iid"`
			CID     int     `json:"cid"`
			GameID  int64   `json:"gameid"`
			AckIID  int     `json:"ackiid"`
			Targets []int64 `json:"targets"`
			Zenith  float64 `json:"zthalt"`
			Killer  struct {
				GameID int64 `json:"gameid"`
			} `json:"killer"`
			Victim struct {
				GameID int64 `json:"gameid"`
			} `json:"victim"`
		}
		if err := json.Unmarshal(raw.Data, &inner); err != nil {
			return engine.Input{}, false
		}
		in.IGE.Data = engine.IGEInner{Type: inner.Type, Amount: int(inner.Amount), AmountExact: inner.Amount, Size: inner.Size, IID: inner.IID, CID: inner.CID, GameID: inner.GameID, AckIID: inner.AckIID, Targets: inner.Targets, ZenithAltitude: inner.Zenith, Killer: inner.Killer.GameID, Victim: inner.Victim.GameID}
		return in, true
	}
	return engine.Input{}, false
}

func ConfigFor(o *replay.Options, ts string) (engine.Config, error) {
	if entry := stringOr(o.Raw, "garbageentry", "instant"); entry != "instant" && entry != "delayed" && entry != "continuous" {
		return engine.Config{}, fmt.Errorf("unsupported garbage entry %q", entry)
	}
	cfg := engine.Config{
		Seed:                o.Seed,
		BagType:             o.BagType,
		NoSZO:               boolOr(o.Raw, "no_szo", false),
		Stock:               o.Stock,
		InfiniteStock:       o.InfiniteStock,
		UseBombs:            boolOr(o.Raw, "usebombs", false),
		Width:               intOr(o.Raw, "boardwidth", 10),
		Height:              intOr(o.Raw, "boardheight", 20),
		Buffer:              intOr(o.Raw, "boardbuffer", 20),
		KickSet:             stringOr(o.Raw, "kickset", "SRS+"),
		Map:                 stringOr(o.Raw, "map", ""),
		SpinBonuses:         stringOr(o.Raw, "spinbonuses", "T-spins"),
		PassthroughMode:     stringOr(o.Raw, "passthrough", "zero"),
		ReceiveMultiplier:   floatOr(o.Raw, "receivemultiplier", 1),
		ComboTable:          stringOr(o.Raw, "combotable", "multiplier"),
		GarbageBlocking:     stringOr(o.Raw, "garbageblocking", "combo blocking"),
		GarbageTargetBonus:  stringOr(o.Raw, "garbagetargetbonus", "none"),
		B2BChaining:         boolOr(o.Raw, "b2bchaining", false),
		B2BCharging:         boolOr(o.Raw, "b2bcharging", false),
		B2BChargeBase:       intOr(o.Raw, "b2bcharge_base", 0),
		B2BChargeAt:         intOr(o.Raw, "b2bcharge_at", 4),
		OpenerPhase:         intOr(o.Raw, "openerphase", 0),
		GarbageSpeed:        int64(intOr(o.Raw, "garbagespeed", 20)),
		GarbagePhase:        intOr(o.Raw, "garbagephase", 0),
		GarbageEntry:        stringOr(o.Raw, "garbageentry", "instant"),
		GarbageARE:          intOr(o.Raw, "garbageare", 5),
		GarbageAREBump:      intOr(o.Raw, "garbagearebump", 12),
		GarbageHoleSize:     intOr(o.Raw, "garbageholesize", 1),
		GarbageCap:          intOr(o.Raw, "garbagecap", 8),
		GarbageCapMax:       intOr(o.Raw, "garbagecapmax", 40),
		GarbageAbsoluteCap:  intOr(o.Raw, "garbageabsolutecap", 0),
		GarbageCapIncrease:  floatOr(o.Raw, "garbagecapincrease", 0),
		GarbageCapMargin:    floatOr(o.Raw, "garbagecapmargin", 0),
		GarbageSpecialBonus: boolOr(o.Raw, "garbagespecialbonus", false),
		CancelMultiplier:    floatOr(o.Raw, "cancelmultiplier", 1),
		ZenithDuo:           boolOr(o.Raw, "zenith_duo", false),
		GarbageQueue:        boolOr(o.Raw, "garbagequeue", false),
		HasGarbage:          boolOr(o.Raw, "hasgarbage", false),
		GarbageAttackCap:    intOr(o.Raw, "garbageattackcap", 0),
		GarbageMultiplier:   floatOr(o.Raw, "garbagemultiplier", 1),
		GarbageIncrease:     floatOr(o.Raw, "garbageincrease", 0),
		GarbageMargin:       floatOr(o.Raw, "garbagemargin", 0),
		GarbageSeed:         o.Seed,
		GameID:              o.GameID,
		GarbageRounding:     stringOr(o.Raw, "roundmode", "down"),
		AllClear:            boolOr(o.Raw, "allclears", true),
		AllClearGarbage:     intOr(o.Raw, "allclear_garbage", 10),
		AllClearB2B:         intOr(o.Raw, "allclear_b2b", 0),
		AllClearB2BSends:    boolOr(o.Raw, "allclear_b2b_sends", false),
		AllClearB2BDupes:    boolOr(o.Raw, "allclear_b2b_dupes", true),
		AllClearCharges:     boolOr(o.Raw, "allclear_charges", false),
		B2BExtras:           boolOr(o.Raw, "b2bextras", false),
		Levels:              boolOr(o.Raw, "levels", false),
		AbsoluteLines:       boolOr(o.Raw, "absolute_lines", false),
		MasterLevels:        boolOr(o.Raw, "masterlevels", false),
		LevelStatic:         boolOr(o.Raw, "levelstatic", false),
		StartLevel:          intOr(o.Raw, "startinglevel", 1),
		LevelSpeed:          floatOr(o.Raw, "levelspeed", 1),
		LevelStaticSpeed:    intOr(o.Raw, "levelstaticspeed", 10),
		LevelGBase:          floatOr(o.Raw, "levelgbase", 0.8),
		LevelGSpeed:         floatOr(o.Raw, "levelgspeed", 0.007),
		Gravity:             floatOr(o.Raw, "g", 0.02),
		GravityIncrease:     floatOr(o.Raw, "gincrease", 0),
		GravityMargin:       floatOr(o.Raw, "gmargin", 0),
		Version:             intOr(o.Raw, "version", 19),
		InfiniteMovement:    boolOr(o.Raw, "infinite_movement", false),
		GravityMay20G:       boolOr(o.Raw, "gravitymay20g", true),
		LockResets:          intOr(o.Raw, "lockresets", 15),
		ARE:                 intOr(o.Raw, "are", 0),
		LineClearARE:        intOr(o.Raw, "lineclear_are", 0),
		LockTime:            floatOr(o.Raw, "locktime", 30),
		Clutch:              boolOr(o.Raw, "clutch", true),
		Allow180:            boolOr(o.Raw, "allow180", false),
		AllowHardDrop:       boolOr(o.Raw, "allow_harddrop", true),
		DisplayHold:         boolOr(o.Raw, "display_hold", true),
		InfiniteHold:        boolOr(o.Raw, "infinite_hold", false),
		NoLockout:           boolOr(o.Raw, "nolockout", false),
		TopoutIsClear:       o.TopoutIsClear,
		Messiness: engine.Messiness{
			Change:  floatOr(o.Raw, "messiness_change", 1),
			Within:  floatOr(o.Raw, "messiness_inner", 0),
			NoSame:  boolOr(o.Raw, "messiness_nosame", false),
			Timeout: int64(intOr(o.Raw, "messiness_timeout", 0)),
			Center:  boolOr(o.Raw, "messiness_center", false),
		},
	}
	if o.Handling != nil {
		cfg.Handling = engine.Handling{
			ARR:      o.Handling.ARR,
			DAS:      o.Handling.DAS,
			DCD:      o.Handling.DCD,
			SDF:      o.Handling.SDF,
			SafeLock: o.Handling.SafeLock,
			Cancel:   o.Handling.Cancel,
			May20G:   o.Handling.May20G,
			IRS:      o.Handling.IRS,
			IHS:      o.Handling.IHS,
		}
	}
	if t, err := time.Parse(time.RFC3339, ts); err == nil {
		cfg.LegacyGarbage = t.Before(time.Date(2025, 5, 6, 15, 0, 0, 0, time.FixedZone("EDT", -4*3600)))
	}
	switch o.BagType {
	case "", "7-bag", "14-bag", "7+1-bag", "7+2-bag", "7+x-bag", "7-bag+oo", "classic", "pairs",
		"total mayhem", "7+1-lone-bag", "7+2-lone-bag", "14+1-lone-bag", "14+2-lone-bag", "zenith":
		cfg.BagType = o.BagType
		cfg.ZenithVolatile = o.ZenithVolatile
		cfg.Zenith = o.Zenith
		cfg.ZenithAllSpin = o.ZenithAllSpin
		cfg.ZenithMessy = o.ZenithMessy
		cfg.ZenithDoublehole = o.ZenithDouble
		cfg.ZenithGravity = boolOr(o.Raw, "zenith_gravity", false)
		cfg.ZenithExpert = o.ZenithExpert
		cfg.ZenithMods = o.ZenithMods
		if len(o.ZenithMods) > 0 {
			cfg.ZenithMod = o.ZenithMods[0]
		}
		cfg.ZenithGrace = floatListOr(o.Raw, "TEMP_zenith_grace", nil)
	default:
		return cfg, fmt.Errorf("unsupported bag type %q", o.BagType)
	}
	return cfg, nil
}

func floatListOr(raw map[string]json.RawMessage, key string, def []float64) []float64 {
	if raw == nil {
		return def
	}
	v, ok := raw[key]
	if !ok {
		return def
	}
	var out []float64
	if err := json.Unmarshal(v, &out); err == nil {
		return out
	}
	var encoded string
	if err := json.Unmarshal(v, &encoded); err != nil {
		return def
	}
	if err := json.Unmarshal([]byte(encoded), &out); err != nil {
		return def
	}
	return out
}

func intOr(raw map[string]json.RawMessage, key string, def int) int {
	if raw == nil {
		return def
	}
	v, ok := raw[key]
	if !ok {
		return def
	}
	var f float64
	if json.Unmarshal(v, &f) == nil {
		return int(math.Round(f))
	}
	return def
}

func floatOr(raw map[string]json.RawMessage, key string, def float64) float64 {
	if raw == nil {
		return def
	}
	v, ok := raw[key]
	if !ok {
		return def
	}
	var f float64
	if json.Unmarshal(v, &f) == nil {
		return f
	}
	return def
}

func stringOr(raw map[string]json.RawMessage, key, def string) string {
	if raw == nil {
		return def
	}
	v, ok := raw[key]
	if !ok {
		return def
	}
	var s string
	if json.Unmarshal(v, &s) == nil {
		return s
	}
	return def
}

func boolOr(raw map[string]json.RawMessage, key string, def bool) bool {
	if raw == nil {
		return def
	}
	v, ok := raw[key]
	if !ok {
		return def
	}
	var b bool
	if json.Unmarshal(v, &b) == nil {
		return b
	}
	return def
}
