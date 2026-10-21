package engine

import (
	"encoding/json"
	"math"
	"os"
	"testing"
)

type levelParams struct {
	Gravity []struct {
		Level int     `json:"level"`
		G     float64 `json:"g"`
	} `json:"gravity"`
	Needed []struct {
		Level  int `json:"level"`
		Needed int `json:"needed"`
	} `json:"needed"`
	Static []struct {
		Level  int `json:"level"`
		Needed int `json:"needed"`
	} `json:"static"`
	Progression []struct {
		Added      int `json:"added"`
		Lines      int `json:"lines"`
		Level      int `json:"level"`
		LevelLines int `json:"level_lines"`
		Needed     int `json:"needed"`
	} `json:"progression"`
}

func loadLevelParams(t *testing.T) levelParams {
	t.Helper()
	raw, err := os.ReadFile("testdata/levelparams.json")
	if err != nil {
		t.Fatalf("read level params: %v", err)
	}
	var p levelParams
	if err := json.Unmarshal(raw, &p); err != nil {
		t.Fatalf("parse level params: %v", err)
	}
	return p
}

func levelTestEngine(levels bool, start int) *Engine {
	cfg := Config{
		Width:       10,
		Height:      20,
		Buffer:      20,
		Levels:      levels,
		StartLevel:  start,
		LevelSpeed:  1,
		LevelGBase:  0.8,
		LevelGSpeed: 0.007,
	}
	return New(cfg)
}

func TestLevelGravityMatchesClient(t *testing.T) {
	params := loadLevelParams(t)
	cfg := levelTestEngine(true, 1).cfg
	for _, c := range params.Gravity {
		got := levelGravity(c.Level, cfg.LevelGBase, cfg.LevelGSpeed)
		if math.Abs(got-c.G) > 1e-6 {
			t.Errorf("level %d gravity %g, want %g", c.Level, got, c.G)
		}
	}
}

func TestLevelLinesNeededMatchesClient(t *testing.T) {
	params := loadLevelParams(t)
	e := levelTestEngine(true, 1)
	for _, c := range params.Needed {
		e.stats.Level = c.Level
		if got := e.levelLinesNeeded(e.levelConfig()); got != c.Needed {
			t.Errorf("level %d needed %d, want %d", c.Level, got, c.Needed)
		}
	}
	e.cfg.LevelStatic = true
	e.cfg.LevelStaticSpeed = 10
	for _, c := range params.Static {
		e.stats.Level = c.Level
		e.levelLines(0, true, c.Level)
		if got := e.stats.LevelLinesNeeded; got != c.Needed {
			t.Errorf("static level %d needed %d, want %d", c.Level, got, c.Needed)
		}
	}
}

func TestLevelProgressionMatchesClient(t *testing.T) {
	params := loadLevelParams(t)
	e := levelTestEngine(true, 1)
	total := 0
	for _, c := range params.Progression {
		e.levelLines(c.Added, false, 1)
		total += c.Added
		if total != c.Lines {
			t.Fatalf("testdata is inconsistent: cumulative %d, want %d", total, c.Lines)
		}
		if e.stats.Level != c.Level || e.stats.LevelLines != c.LevelLines || e.stats.LevelLinesNeeded != c.Needed {
			t.Errorf("after %d lines: level %d/%d lines %d/%d needed %d/%d",
				total, e.stats.Level, c.Level, e.stats.LevelLines, c.LevelLines, e.stats.LevelLinesNeeded, c.Needed)
		}
	}
	if got := e.effectiveGravity(); math.Abs(got-params.Gravity[7].G) > 1e-6 {
		t.Errorf("gravity at level 7 is %g, want %g", got, params.Gravity[7].G)
	}
}

func TestMasterLevelsTightenLocks(t *testing.T) {
	e := levelTestEngine(true, 1)
	if e.cfg.MasterLevels {
		t.Fatal("master levels must be opt-in")
	}
	e.cfg.MasterLevels = true
	e.stats.Level = 25
	e.levelLines(0, true, 25)
	if e.cfg.LockTime != 30-5 {
		t.Errorf("lock time at level 25 is %v, want 25", e.cfg.LockTime)
	}
	e.stats.Level = 50
	e.levelLines(0, true, 50)
	if e.cfg.LockResets != 15-5 {
		t.Errorf("lock resets at level 50 are %d, want 10", e.cfg.LockResets)
	}
}

func TestAbsoluteLinesKeepsTheStartingLevel(t *testing.T) {
	e := levelTestEngine(true, 1)
	e.cfg.AbsoluteLines = true
	e.cfg.StartLevel = 15
	e.init()
	if e.stats.Level != 15 || e.stats.LevelLines != 0 {
		t.Fatalf("absolute start: level %d lines %d, want 15 and 0", e.stats.Level, e.stats.LevelLines)
	}
	wantG := levelGravity(15, e.cfg.LevelGBase, e.cfg.LevelGSpeed)
	if got := e.gravity.get(); got != wantG {
		t.Fatalf("absolute start gravity %g, want %g", got, wantG)
	}
	e.levelLines(30, false, 0)
	if e.stats.Level != 15 {
		t.Fatalf("absolute lines levelled to %d, want to stay at 15", e.stats.Level)
	}
}
