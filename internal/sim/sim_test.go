package sim

import (
	"encoding/json"
	"testing"

	"github.com/icly-dev/goteto/internal/replay"
)

func TestConfigForRejectsUnknownGarbageEntry(t *testing.T) {
	opts := &replay.Options{Raw: map[string]json.RawMessage{
		"garbageentry": json.RawMessage(`"sideways"`),
	}}
	if _, err := ConfigFor(opts, "2026-01-01T00:00:00Z"); err == nil {
		t.Fatal("ConfigFor accepted an unknown garbage entry mode")
	}
}

func TestConfigForMapsGarbageEntryModes(t *testing.T) {
	for _, mode := range []string{"instant", "delayed", "continuous"} {
		opts := &replay.Options{Raw: map[string]json.RawMessage{
			"garbageentry":   json.RawMessage(`"` + mode + `"`),
			"garbageare":     json.RawMessage(`7`),
			"garbagearebump": json.RawMessage(`0`),
		}}
		cfg, err := ConfigFor(opts, "2026-01-01T00:00:00Z")
		if err != nil {
			t.Fatalf("%s: %v", mode, err)
		}
		if cfg.GarbageEntry != mode || cfg.GarbageARE != 7 {
			t.Fatalf("%s: got entry %q are %d", mode, cfg.GarbageEntry, cfg.GarbageARE)
		}
	}
}

func TestConfigForMapsGarbageQueue(t *testing.T) {
	off, err := ConfigFor(&replay.Options{}, "2026-01-01T00:00:00Z")
	if err != nil {
		t.Fatalf("config: %v", err)
	}
	if off.GarbageQueue {
		t.Fatal("garbagequeue defaults to false in the client options list")
	}
	on, err := ConfigFor(&replay.Options{Raw: map[string]json.RawMessage{
		"garbagequeue": json.RawMessage(`true`),
	}}, "2026-01-01T00:00:00Z")
	if err != nil {
		t.Fatalf("config: %v", err)
	}
	if !on.GarbageQueue {
		t.Fatal("garbagequeue=true must reach the engine")
	}
}

func TestConfigForUsesClientOptionDefaults(t *testing.T) {
	cfg, err := ConfigFor(&replay.Options{}, "2026-01-01T00:00:00Z")
	if err != nil {
		t.Fatalf("config: %v", err)
	}
	checks := []struct {
		name string
		got  any
		want any
	}{
		{"kickset", cfg.KickSet, "SRS+"},
		{"spinbonuses", cfg.SpinBonuses, "T-spins"},
		{"passthrough", cfg.PassthroughMode, "zero"},
		{"combotable", cfg.ComboTable, "multiplier"},
		{"garbageblocking", cfg.GarbageBlocking, "combo blocking"},
		{"garbagetargetbonus", cfg.GarbageTargetBonus, "none"},
		{"b2bchaining", cfg.B2BChaining, false},
		{"b2bcharging", cfg.B2BCharging, false},
		{"b2bcharge_base", cfg.B2BChargeBase, 0},
		{"b2bcharge_at", cfg.B2BChargeAt, 4},
		{"openerphase", cfg.OpenerPhase, 0},
		{"garbagespeed", cfg.GarbageSpeed, int64(20)},
		{"garbageentry", cfg.GarbageEntry, "instant"},
		{"garbageare", cfg.GarbageARE, 5},
		{"garbagearebump", cfg.GarbageAREBump, 12},
		{"garbageholesize", cfg.GarbageHoleSize, 1},
		{"garbagecap", cfg.GarbageCap, 8},
		{"garbagecapmax", cfg.GarbageCapMax, 40},
		{"garbageabsolutecap", cfg.GarbageAbsoluteCap, 0},
		{"garbagecapincrease", cfg.GarbageCapIncrease, float64(0)},
		{"garbagecapmargin", cfg.GarbageCapMargin, float64(0)},
		{"garbagespecialbonus", cfg.GarbageSpecialBonus, false},
		{"garbageattackcap", cfg.GarbageAttackCap, 0},
		{"garbagemultiplier", cfg.GarbageMultiplier, float64(1)},
		{"garbageincrease", cfg.GarbageIncrease, float64(0)},
		{"garbagemargin", cfg.GarbageMargin, float64(0)},
		{"roundmode", cfg.GarbageRounding, "down"},
		{"allclears", cfg.AllClear, true},
		{"allclear_garbage", cfg.AllClearGarbage, 10},
		{"allclear_b2b", cfg.AllClearB2B, 0},
		{"g", cfg.Gravity, 0.02},
		{"gincrease", cfg.GravityIncrease, float64(0)},
		{"gmargin", cfg.GravityMargin, float64(0)},
		{"infinite_movement", cfg.InfiniteMovement, false},
		{"gravitymay20g", cfg.GravityMay20G, true},
		{"lockresets", cfg.LockResets, 15},
		{"are", cfg.ARE, 0},
		{"lineclear_are", cfg.LineClearARE, 0},
		{"locktime", cfg.LockTime, float64(30)},
		{"clutch", cfg.Clutch, true},
		{"allow180", cfg.Allow180, false},
		{"allow_harddrop", cfg.AllowHardDrop, true},
		{"display_hold", cfg.DisplayHold, true},
		{"nolockout", cfg.NoLockout, false},
		{"usebombs", cfg.UseBombs, false},
		{"receivemultiplier", cfg.ReceiveMultiplier, float64(1)},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s: got %v, client default is %v", c.name, c.got, c.want)
		}
	}
}

func TestConfigForMapsGarbagePresenceAndBuffer(t *testing.T) {
	off, err := ConfigFor(&replay.Options{}, "2026-01-01T00:00:00Z")
	if err != nil {
		t.Fatalf("config: %v", err)
	}
	if off.HasGarbage {
		t.Fatal("hasgarbage defaults to false in the client options list")
	}
	if off.Buffer != 20 {
		t.Fatalf("boardbuffer %d, want the client default 20", off.Buffer)
	}
	on, err := ConfigFor(&replay.Options{Raw: map[string]json.RawMessage{
		"hasgarbage":  json.RawMessage(`true`),
		"boardbuffer": json.RawMessage(`8`),
	}}, "2026-01-01T00:00:00Z")
	if err != nil {
		t.Fatalf("config: %v", err)
	}
	if !on.HasGarbage {
		t.Fatal("hasgarbage=true must reach the engine")
	}
	if on.Buffer != 8 {
		t.Fatalf("boardbuffer %d, want 8", on.Buffer)
	}
	zero, err := ConfigFor(&replay.Options{Raw: map[string]json.RawMessage{
		"boardbuffer": json.RawMessage(`0`),
	}}, "2026-01-01T00:00:00Z")
	if err != nil {
		t.Fatalf("config: %v", err)
	}
	if zero.Buffer != 0 {
		t.Fatalf("boardbuffer %d, want the option value 0", zero.Buffer)
	}
}

func TestFloatListOrParsesAnEncodedString(t *testing.T) {
	raw := map[string]json.RawMessage{
		"TEMP_zenith_grace": json.RawMessage(`"[0, 3.8, 3.0, 2.3]"`),
	}
	got := floatListOr(raw, "TEMP_zenith_grace", nil)
	want := []float64{0, 3.8, 3.0, 2.3}
	if len(got) != len(want) {
		t.Fatalf("grace table %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("grace table %v, want %v", got, want)
		}
	}
}

func TestConfigForMapsZenithExpert(t *testing.T) {
	opts := &replay.Options{Zenith: true, ZenithExpert: true}
	cfg, err := ConfigFor(opts, "2026-01-01T00:00:00Z")
	if err != nil {
		t.Fatalf("ConfigFor: %v", err)
	}
	if !cfg.ZenithExpert {
		t.Fatal("ConfigFor dropped the zenith_expert option")
	}
}
