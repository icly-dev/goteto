package replay

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func fixturePlayer(id, username string, gameID, seed, frames, attack, pieces, cleared, sent, received, btb int, reason string) map[string]any {
	return map[string]any{
		"id":           id,
		"username":     username,
		"active":       true,
		"alive":        true,
		"naturalorder": 0,
		"shadows":      []any{},
		"shadowedBy":   []any{nil, nil},
		"lifetime":     frames * 1000 / 60,
		"stats":        map[string]any{},
		"replay": map[string]any{
			"frames": frames,
			"events": []any{
				map[string]any{"frame": 0, "type": "start", "data": map[string]any{}},
				map[string]any{"frame": frames, "type": "end", "data": map[string]any{}},
			},
			"options": map[string]any{
				"version": 19, "seed": seed, "gameid": gameID, "username": username,
				"mission_type": "mission_versus",
			},
			"results": map[string]any{
				"gameoverreason": reason,
				"stats": map[string]any{
					"lines":        attack,
					"piecesplaced": pieces,
					"finaltime":    float64(frames) * 1000 / 60,
					"btb":          btb,
					"garbage": map[string]any{
						"sent": sent, "received": received, "attack": attack, "cleared": cleared,
					},
				},
				"aggregatestats": map[string]any{"apm": 1.0, "pps": 1.0, "vsscore": 1.0},
			},
		},
	}
}

func fixtureDoc(t *testing.T, users []map[string]any, leaderboard []map[string]any, rounds []any) string {
	t.Helper()
	doc := map[string]any{
		"id": "fixture", "gamemode": "versus", "ts": "2025-01-01T00:00:00Z", "version": 1,
		"users": users,
		"replay": map[string]any{
			"leaderboard": leaderboard,
			"rounds":      rounds,
		},
	}
	b, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func fixtureLBEntry(id, username string, wins int) map[string]any {
	return map[string]any{
		"id": id, "username": username, "active": true, "naturalorder": 0,
		"shadows": []any{}, "shadowedBy": []any{nil, nil}, "wins": wins,
		"stats": map[string]any{"apm": 999.0, "targetingfactor": 7},
	}
}

func writeFixture(t *testing.T, name, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func fixtureSources(t *testing.T) (a, b *File) {
	t.Helper()
	alice0 := fixturePlayer("u1", "alice", 10, 111, 1000, 100, 200, 50, 80, 60, 3, "winner")
	bob0 := fixturePlayer("u2", "bob", 11, 111, 1000, 50, 100, 25, 40, 90, 1, "topout")
	bob1 := fixturePlayer("u2", "bob", 20, 222, 500, 25, 50, 10, 20, 30, 2, "winner")
	alice1 := fixturePlayer("u1", "alice", 21, 222, 500, 20, 40, 5, 15, 25, 0, "")
	carol := fixturePlayer("u3", "carol", 30, 333, 800, 80, 160, 40, 64, 10, 4, "winner")
	alice2 := fixturePlayer("u1", "alice", 31, 333, 800, 40, 80, 20, 30, 15, 1, "")
	docA := fixtureDoc(t,
		[]map[string]any{
			{"id": "u1", "username": "alice", "avatar_revision": 42},
			{"id": "u2", "username": "bob"},
		},
		[]map[string]any{fixtureLBEntry("u1", "alice", 1), fixtureLBEntry("u2", "bob", 1)},
		[]any{[]any{alice0, bob0}, []any{bob1, alice1}},
	)
	docB := fixtureDoc(t,
		[]map[string]any{
			{"id": "u3", "username": "carol"},
			{"id": "u1", "username": "alice"},
		},
		[]map[string]any{fixtureLBEntry("u3", "carol", 0)},
		[]any{[]any{carol, alice2}},
	)
	af, err := Load(writeFixture(t, "a.ttrm", docA))
	if err != nil {
		t.Fatal(err)
	}
	bf, err := Load(writeFixture(t, "b.ttrm", docB))
	if err != nil {
		t.Fatal(err)
	}
	return af, bf
}

func lbByUsername(t *testing.T, f *File) map[string]map[string]any {
	t.Helper()
	out := make(map[string]map[string]any)
	for _, raw := range f.RawLeaderboard {
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatal(err)
		}
		name, _ := m["username"].(string)
		out[name] = m
	}
	return out
}

func approx(t *testing.T, what string, got any, want float64) {
	t.Helper()
	g, ok := got.(float64)
	if !ok {
		t.Fatalf("%s = %v (%T), want %v", what, got, got, want)
	}
	if math.Abs(g-want) > 1e-9 {
		t.Fatalf("%s = %v, want %v", what, g, want)
	}
}

func TestComposeMergeRecalculatesLeaderboard(t *testing.T) {
	a, b := fixtureSources(t)
	buf := &File{}
	if err := buf.AppendRound(a, 1); err != nil {
		t.Fatal(err)
	}
	if err := buf.AppendRound(b, 0); err != nil {
		t.Fatal(err)
	}
	if len(buf.Replay.Rounds) != 2 || len(buf.RawRounds) != 2 {
		t.Fatalf("rounds typed/raw = %d/%d", len(buf.Replay.Rounds), len(buf.RawRounds))
	}
	// Recorded order preserved: bob first in A round 1.
	if buf.Replay.Rounds[0][0].Username != "bob" {
		t.Fatalf("round0 player0 = %q, want bob", buf.Replay.Rounds[0][0].Username)
	}
	// Users: template order, then carol appended; avatar_revision preserved.
	if len(buf.RawUsers) != 3 {
		t.Fatalf("users = %d, want 3", len(buf.RawUsers))
	}
	var firstUser map[string]any
	if err := json.Unmarshal(buf.RawUsers[0], &firstUser); err != nil {
		t.Fatal(err)
	}
	if firstUser["avatar_revision"] != float64(42) {
		t.Fatalf("avatar_revision = %v", firstUser["avatar_revision"])
	}
	lb := lbByUsername(t, buf)
	alice, ok := lb["alice"]
	if !ok {
		t.Fatalf("leaderboard missing alice: %v", lb)
	}
	if alice["wins"] != float64(0) {
		t.Fatalf("alice wins = %v, want 0", alice["wins"])
	}
	ast := alice["stats"].(map[string]any)
	approx(t, "alice apm", ast["apm"], 60.0*3600/1300)
	approx(t, "alice pps", ast["pps"], 120.0*60/1300)
	approx(t, "alice vsscore", ast["vsscore"], 85.0*6000/1300)
	if ast["garbagesent"] != float64(45) || ast["garbagereceived"] != float64(40) {
		t.Fatalf("alice garbage = %v/%v", ast["garbagesent"], ast["garbagereceived"])
	}
	if ast["btb"] != float64(1) || ast["rank"] != float64(2) || ast["targetingfactor"] != float64(7) {
		t.Fatalf("alice stats btb/rank/targeting = %v/%v/%v", ast["btb"], ast["rank"], ast["targetingfactor"])
	}
	bob := lb["bob"]
	if bob["wins"] != float64(1) {
		t.Fatalf("bob wins = %v", bob["wins"])
	}
	carol, ok := lb["carol"]
	if !ok {
		t.Fatalf("leaderboard missing synthesized carol")
	}
	cst := carol["stats"].(map[string]any)
	approx(t, "carol apm", cst["apm"], 80.0*3600/800)
	if cst["garbagesent"] != float64(64) || carol["wins"] != float64(1) || cst["kills"] != float64(1) {
		t.Fatalf("carol = %v %v %v", carol["wins"], cst["garbagesent"], cst["kills"])
	}
	out, err := buf.Dump()
	if err != nil {
		t.Fatal(err)
	}
	reloaded, err := Load(writeFixture(t, "dumped.ttrm", string(out)))
	if err != nil {
		t.Fatal(err)
	}
	if !reloaded.IsMultilog() || len(reloaded.Replay.Rounds) != 2 {
		t.Fatalf("dumped reload rounds = %d", len(reloaded.Replay.Rounds))
	}
	if got := reloaded.Replay.Rounds[0][0].Replay.Options.Seed; got != 222 {
		t.Fatalf("dumped round0 seed = %d, want 222", got)
	}
	if got := reloaded.Replay.Rounds[1][0].Replay.Options.Seed; got != 333 {
		t.Fatalf("dumped round1 seed = %d, want 333", got)
	}
	var dumped map[string]any
	if err := json.Unmarshal(out, &dumped); err != nil {
		t.Fatal(err)
	}
	if dumped["gamemode"] != "versus" || dumped["version"] != float64(1) {
		t.Fatalf("dumped header = %v/%v", dumped["gamemode"], dumped["version"])
	}
}

func TestComposeEditSwapRemoveReplaceMove(t *testing.T) {
	a, b := fixtureSources(t)
	buf := &File{}
	for i := range a.Replay.Rounds {
		if err := buf.AppendRound(a, i); err != nil {
			t.Fatal(err)
		}
	}
	win := 9
	name := "player"
	if err := buf.EditLeaderboard("alice", &name, &win, nil); err != nil {
		t.Fatal(err)
	}
	lb := lbByUsername(t, buf)
	if lb["player"]["wins"] != float64(9) {
		t.Fatalf("edited wins = %v", lb["player"]["wins"])
	}
	var u0 map[string]any
	if err := json.Unmarshal(buf.RawUsers[0], &u0); err != nil {
		t.Fatal(err)
	}
	if u0["username"] != "player" || u0["avatar_revision"] != float64(42) {
		t.Fatalf("renamed user = %v", u0)
	}
	if err := buf.EditLeaderboard("nobody", &name, nil, nil); err == nil {
		t.Fatal("want error for unknown player")
	}
	if err := buf.AppendRound(b, 0); err != nil {
		t.Fatal(err)
	}
	lb = lbByUsername(t, buf)
	if lb["player"]["wins"] != float64(1) {
		t.Fatalf("wins after merge recalc = %v, want 1 (alice round0 win)", lb["player"]["wins"])
	}
	if err := buf.SwapPlayers(1, 0, 1); err != nil {
		t.Fatal(err)
	}
	if buf.Replay.Rounds[1][0].Username != "alice" {
		t.Fatalf("after swap round1 player0 = %q", buf.Replay.Rounds[1][0].Username)
	}
	if err := buf.MoveRound(2, 0); err != nil {
		t.Fatal(err)
	}
	if got := buf.Replay.Rounds[0][0].Replay.Options.Seed; got != 333 {
		t.Fatalf("after move round0 seed = %d, want 333", got)
	}
	if err := buf.ReplaceRound(0, a, 0); err != nil {
		t.Fatal(err)
	}
	if got := buf.Replay.Rounds[0][0].Replay.Options.Seed; got != 111 {
		t.Fatalf("after replace round0 seed = %d, want 111", got)
	}
	if err := buf.RemoveRound(2); err != nil {
		t.Fatal(err)
	}
	if len(buf.Replay.Rounds) != 2 || len(buf.RawRounds) != 2 {
		t.Fatalf("after remove rounds = %d/%d", len(buf.Replay.Rounds), len(buf.RawRounds))
	}
	lb = lbByUsername(t, buf)
	if _, ok := lb["carol"]; ok {
		t.Fatalf("carol should drop out of leaderboard after her round was replaced")
	}
	if err := buf.SwapPlayers(0, 0, 9); err == nil {
		t.Fatal("want swap index error")
	}
	if err := buf.RemoveRound(9); err == nil {
		t.Fatal("want remove index error")
	}
}

func TestComposeRefusesSingleGameSources(t *testing.T) {
	_, b := fixtureSources(t)
	single, err := Load(writeFixture(t, "single.ttr", sampleSingle))
	if err != nil {
		t.Fatal(err)
	}
	if single.IsMultilog() {
		t.Fatal("single .ttr must not be multilog")
	}
	buf := &File{}
	if err := buf.AppendRound(single, 0); err == nil {
		t.Fatal("want error merging .ttr source")
	}
	if err := buf.AppendRound(b, 0); err != nil {
		t.Fatal(err)
	}
	if err := buf.ReplaceRound(0, single, 0); err == nil {
		t.Fatal("want error replacing with .ttr source")
	}
	if _, err := single.Dump(); err == nil {
		t.Fatal("want dump error for .ttr")
	}
	empty := &File{}
	if _, err := empty.Dump(); err == nil {
		t.Fatal("want dump error for empty buffer")
	}
	_ = b
}
