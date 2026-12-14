package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const attackScript = "LLLLHLHRRHCCCRRRRRHRRHCCHLLLHLHLLLHCCLLLHLLLHCLHRRHLLLHCCCRRRRRHCHCRRHLHCCRRRRHRRHCCRRRRHCCRRRHCLH"

func attackReplay(t *testing.T) string {
	t.Helper()
	keys := map[byte]string{'L': "moveLeft", 'R': "moveRight", 'C': "rotateCW", 'H': "hardDrop"}
	events := []map[string]any{{"frame": 0, "type": "start", "data": map[string]any{}}}
	for frame := 0; frame < len(attackScript); frame++ {
		key, ok := keys[attackScript[frame]]
		if !ok {
			t.Fatalf("unknown key script byte %q", attackScript[frame])
		}
		events = append(events,
			map[string]any{"frame": frame, "type": "keydown", "data": map[string]any{"key": key, "subframe": 0}},
			map[string]any{"frame": frame, "type": "keyup", "data": map[string]any{"key": key, "subframe": 0.01}},
		)
	}
	events = append(events, map[string]any{"frame": len(attackScript) - 1, "type": "end", "data": map[string]any{}})
	doc := map[string]any{
		"id":       "synthetic-spike",
		"gamemode": "versus",
		"ts":       "2026-01-02T03:04:05.000Z",
		"version":  1,
		"users":    []map[string]any{{"_id": "u1", "username": "alice"}},
		"replay": map[string]any{
			"frames": len(attackScript) - 1,
			"events": events,
			"options": map[string]any{
				"version":           19,
				"seed":              1,
				"mission_type":      "mission_versus",
				"hasgarbage":        true,
				"garbagemultiplier": 30,
				"gameid":            101,
				"boardwidth":        10,
				"boardheight":       20,
				"boardbuffer":       20,
				"g":                 0.02,
				"handling":          map[string]any{"arr": 0, "das": 1, "sdf": 6},
				"allow_harddrop":    true,
			},
			"results": map[string]any{"gameoverreason": "winner", "stats": map[string]any{}},
		},
	}
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "spike.ttr")
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestServerTimelineReportsStatsDeltasAndAttacks(t *testing.T) {
	path := attackReplay(t)
	responses := runTestServer(t,
		`{"command":"hello","data":{"version":1}}`,
		`{"command":"load","data":{"path":`+strconv.Quote(path)+`}}`,
		`{"command":"timeline","data":{"id":"r1","round":0,"player":"alice"}}`,
	)
	if len(responses) != 3 {
		t.Fatalf("responses = %d, want 3", len(responses))
	}
	if responses[2].Command != "timeline" {
		t.Fatalf("command = %q, want timeline", responses[2].Command)
	}
	var result timelineResult
	if err := json.Unmarshal(responses[2].Data, &result); err != nil {
		t.Fatal(err)
	}
	if result.ID != "r1" || result.Player != "alice" || result.LastFrame != len(attackScript)-1 {
		t.Fatalf("timeline header = %+v", result)
	}
	if len(result.Entries) == 0 {
		t.Fatal("timeline entries empty")
	}
	var inputs float64
	var attackEntry *timelineEntry
	var clearEntry *timelineEntry
	for i := range result.Entries {
		entry := &result.Entries[i]
		if v, ok := entry.Stats["inputs"].(float64); ok {
			inputs = v
		}
		if _, ok := entry.Stats["lines"]; ok {
			clearEntry = entry
		}
		if len(entry.Attacks) > 0 {
			attackEntry = entry
		}
	}
	if inputs != float64(len(attackScript)) {
		t.Fatalf("final inputs = %v, want %d", inputs, len(attackScript))
	}
	if clearEntry == nil {
		t.Fatal("no entry reports line-clear stat changes")
	}
	if _, ok := clearEntry.Stats["clears"]; !ok {
		t.Fatalf("line-clear entry lacks full clears object: %+v", clearEntry)
	}
	if attackEntry == nil || attackEntry.Frame != len(attackScript)-1 {
		t.Fatalf("attack entry = %+v", attackEntry)
	}
	if len(attackEntry.Attacks) != 1 {
		t.Fatalf("attacks = %d, want 1", len(attackEntry.Attacks))
	}
	attack := attackEntry.Attacks[0]
	if attack.Frame != attackEntry.Frame || attack.B2BAfter != 0 || attack.Combo != 3 {
		t.Fatalf("attack = %+v", attack)
	}
	if len(attack.Packets) != 1 || attack.Packets[0].Sent != 37 {
		t.Fatalf("attack packets = %+v, want one packet sent 37", attack.Packets)
	}
}

func TestServerTimelineErrors(t *testing.T) {
	path := testReplay(t)
	responses := runTestServer(t,
		`{"command":"hello","data":{"version":1}}`,
		`{"command":"load","data":{"path":`+strconv.Quote(path)+`}}`,
		`{"command":"timeline","data":{"id":"r1","round":0,"player":"alice"}}`,
		`{"command":"timeline","data":{"id":"missing"}}`,
		`{"command":"timeline","data":{"id":"r1","round":9,"player":"alice"}}`,
		`{"command":"timeline","data":{"id":"r1","round":0,"player":"nobody"}}`,
		`{"command":"timeline","data":{"id":"r1","round":0,"player":"alice"}}`,
	)
	if len(responses) != 7 {
		t.Fatalf("responses = %d, want 7", len(responses))
	}
	for _, i := range []int{3, 4, 5} {
		if responses[i].Command != "error" {
			t.Fatalf("response %d = %q, want error", i, responses[i].Command)
		}
		var e struct {
			Request string `json:"request"`
			Message string `json:"message"`
		}
		if err := json.Unmarshal(responses[i].Data, &e); err != nil {
			t.Fatal(err)
		}
		if e.Request != "timeline" || !strings.HasPrefix(e.Message, "timeline:") {
			t.Fatalf("error %d = %+v", i, e)
		}
	}
	var result timelineResult
	if err := json.Unmarshal(responses[2].Data, &result); err != nil {
		t.Fatal(err)
	}
	if result.Player != "alice" || result.LastFrame != 5 {
		t.Fatalf("timeline = %+v", result)
	}
	if result.Entries == nil {
		t.Fatal("entries is nil, want an empty or populated array")
	}
	var repeat timelineResult
	if err := json.Unmarshal(responses[6].Data, &repeat); err != nil {
		t.Fatal(err)
	}
	if len(repeat.Entries) != len(result.Entries) {
		t.Fatalf("repeat entries = %d, want %d", len(repeat.Entries), len(result.Entries))
	}
}
