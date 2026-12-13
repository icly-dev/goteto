package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func composePlayer(id, username string, gameID, seed, sent int, reason string) map[string]any {
	return map[string]any{
		"id": id, "username": username, "active": true, "alive": true,
		"naturalorder": 0, "lifetime": 0, "stats": map[string]any{},
		"replay": map[string]any{
			"frames": 5,
			"events": []any{
				map[string]any{"frame": 0, "type": "start"},
				map[string]any{"frame": 0, "type": "keydown", "data": map[string]any{"key": "moveLeft", "subframe": 0}},
				map[string]any{"frame": 2, "type": "keyup", "data": map[string]any{"key": "moveLeft", "subframe": 0}},
			},
			"options": map[string]any{"seed": seed, "gameid": gameID, "username": username, "version": 19},
			"results": map[string]any{
				"gameoverreason": reason,
				"stats": map[string]any{
					"garbage": map[string]any{"sent": sent, "received": 0, "attack": 0, "cleared": 0},
				},
			},
		},
	}
}

func composeDoc(t *testing.T, users []map[string]any, leaderboard []map[string]any, rounds []any) string {
	t.Helper()
	doc := map[string]any{
		"id": "fixture", "gamemode": "versus", "ts": "2025-01-01T00:00:00Z", "version": 1,
		"users":  users,
		"replay": map[string]any{"leaderboard": leaderboard, "rounds": rounds},
	}
	b, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func composeLB(id, username string, wins int) map[string]any {
	return map[string]any{
		"id": id, "username": username, "wins": wins,
		"stats": map[string]any{"apm": 999.0, "garbagesent": 999},
	}
}

func composeFixtures(t *testing.T) (string, string) {
	t.Helper()
	alice0 := composePlayer("u1", "alice", 10, 111, 80, "winner")
	bob0 := composePlayer("u2", "bob", 11, 111, 40, "")
	bob1 := composePlayer("u2", "bob", 20, 222, 20, "winner")
	alice1 := composePlayer("u1", "alice", 21, 222, 15, "")
	carol := composePlayer("u3", "carol", 30, 333, 64, "winner")
	alice2 := composePlayer("u1", "alice", 31, 333, 30, "")
	docA := composeDoc(t,
		[]map[string]any{{"id": "u1", "username": "alice"}, {"id": "u2", "username": "bob"}},
		[]map[string]any{composeLB("u1", "alice", 7), composeLB("u2", "bob", 7)},
		[]any{[]any{alice0, bob0}, []any{bob1, alice1}},
	)
	docB := composeDoc(t,
		[]map[string]any{{"id": "u3", "username": "carol"}, {"id": "u1", "username": "alice"}},
		[]map[string]any{composeLB("u3", "carol", 7)},
		[]any{[]any{carol, alice2}},
	)
	dir := t.TempDir()
	pa := filepath.Join(dir, "a.ttrm")
	pb := filepath.Join(dir, "b.ttrm")
	if err := os.WriteFile(pa, []byte(docA), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pb, []byte(docB), 0o644); err != nil {
		t.Fatal(err)
	}
	return pa, pb
}

func lbEntry(t *testing.T, res wireResponse, username string) map[string]any {
	t.Helper()
	var shown showLeaderboardResult
	if err := json.Unmarshal(res.Data, &shown); err != nil {
		t.Fatal(err)
	}
	for _, raw := range shown.Leaderboard {
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatal(err)
		}
		if m["username"] == username {
			return m
		}
	}
	t.Fatalf("leaderboard has no %q entry: %v", username, shown.Leaderboard)
	return nil
}

func TestServerComposeReplay(t *testing.T) {
	pa, pb := composeFixtures(t)
	responses := runTestServer(t,
		`{"command":"hello","data":{"version":1}}`,
		`{"command":"load","data":{"path":`+strconv.Quote(pa)+`}}`,
		`{"command":"load","data":{"path":`+strconv.Quote(pb)+`}}`,
		`{"command":"create_replay","data":{"id":"custom_1"}}`,
		`{"command":"merge_round","data":{"id":"custom_1","source_id":"r1","round":1}}`,
		`{"command":"merge_round","data":{"id":"custom_1","source_id":"r2","round":0}}`,
		`{"command":"show_leaderboard","data":{"id":"custom_1"}}`,
		`{"command":"edit_leaderboard","data":{"id":"custom_1","player":"alice","username":"player"}}`,
		`{"command":"swap_players","data":{"id":"custom_1","round":0,"from":0,"to":1}}`,
		`{"command":"simulate","data":{"id":"custom_1","round":0,"player":"alice"}}`,
		`{"command":"dump_replay","data":{"id":"custom_1"}}`,
	)
	want := []string{"hello", "load", "load", "create_replay", "merge_round", "merge_round", "show_leaderboard", "edit_leaderboard", "swap_players", "simulate", "dump_replay"}
	if len(responses) != len(want) {
		t.Fatalf("responses = %d, want %d: %+v", len(responses), len(want), responses)
	}
	for i, command := range want {
		if responses[i].Command != command {
			t.Fatalf("response %d = %q, want %q", i, responses[i].Command, command)
		}
	}
	created := responses[6]
	alice := lbEntry(t, created, "alice")
	if alice["wins"] != float64(0) {
		t.Fatalf("alice wins = %v, want recalculated 0", alice["wins"])
	}
	ast := alice["stats"].(map[string]any)
	if ast["garbagesent"] != float64(45) {
		t.Fatalf("alice garbagesent = %v, want 15+30", ast["garbagesent"])
	}
	bob := lbEntry(t, created, "bob")
	if bob["wins"] != float64(1) {
		t.Fatalf("bob wins = %v, want 1", bob["wins"])
	}
	carol := lbEntry(t, created, "carol")
	if carol["wins"] != float64(1) || carol["stats"].(map[string]any)["garbagesent"] != float64(64) {
		t.Fatalf("carol = %v %v", carol["wins"], carol["stats"])
	}
	edited := lbEntry(t, responses[7], "player")
	if ast2 := edited["stats"].(map[string]any); ast2["garbagesent"] != float64(45) {
		t.Fatalf("edited alice garbagesent = %v", ast2["garbagesent"])
	}
	var dump dumpReplayResult
	if err := json.Unmarshal(responses[10].Data, &dump); err != nil {
		t.Fatal(err)
	}
	if dump.ID != "custom_1" || len(dump.Replay) == 0 {
		t.Fatalf("dump = %+v", dump)
	}
	var doc struct {
		Users []struct {
			ID       string `json:"id"`
			Username string `json:"username"`
		} `json:"users"`
		Replay struct {
			Rounds [][]struct {
				Username string `json:"username"`
			} `json:"rounds"`
		} `json:"replay"`
	}
	if err := json.Unmarshal(dump.Replay, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Users) != 3 || doc.Users[0].Username != "player" {
		t.Fatalf("dump users = %+v", doc.Users)
	}
	if len(doc.Replay.Rounds) != 2 {
		t.Fatalf("dump rounds = %d", len(doc.Replay.Rounds))
	}
	if doc.Replay.Rounds[0][0].Username != "alice" || doc.Replay.Rounds[0][1].Username != "bob" {
		t.Fatalf("dump round0 after swap = %+v", doc.Replay.Rounds[0])
	}
	if doc.Replay.Rounds[1][0].Username != "carol" || doc.Replay.Rounds[1][1].Username != "alice" {
		t.Fatalf("dump round1 = %+v", doc.Replay.Rounds[1])
	}
	dumpedPath := filepath.Join(t.TempDir(), "composed.ttrm")
	if err := os.WriteFile(dumpedPath, dump.Replay, 0o644); err != nil {
		t.Fatal(err)
	}
	origSim := runTestServer(t,
		`{"command":"hello","data":{"version":1}}`,
		`{"command":"load","data":{"path":`+strconv.Quote(pa)+`}}`,
		`{"command":"load","data":{"path":`+strconv.Quote(pb)+`}}`,
		`{"command":"simulate","data":{"id":"r1","round":1}}`,
		`{"command":"simulate","data":{"id":"r2","round":0}}`,
	)
	dumpedSim := runTestServer(t,
		`{"command":"hello","data":{"version":1}}`,
		`{"command":"load","data":{"path":`+strconv.Quote(dumpedPath)+`}}`,
		`{"command":"simulate","data":{"id":"r1"}}`,
	)
	var wantResults []simulateResult
	for _, res := range origSim[3:] {
		var sim simulateResponse
		if err := json.Unmarshal(res.Data, &sim); err != nil {
			t.Fatal(err)
		}
		wantResults = append(wantResults, sim.Results...)
	}
	var got simulateResponse
	if err := json.Unmarshal(dumpedSim[2].Data, &got); err != nil {
		t.Fatal(err)
	}
	if got.ID != "r1" {
		t.Fatalf("simulate id = %q, want r1", got.ID)
	}
	var simInline simulateResponse
	if err := json.Unmarshal(responses[9].Data, &simInline); err != nil {
		t.Fatal(err)
	}
	if simInline.ID != "custom_1" {
		t.Fatalf("composed simulate id = %q, want custom_1", simInline.ID)
	}
	if len(got.Results) != len(wantResults) {
		t.Fatalf("dumped simulate players = %d, want %d", len(got.Results), len(wantResults))
	}
	byKey := make(map[string]simulateResult)
	for _, r := range got.Results {
		byKey[strconv.Itoa(r.Round)+":"+r.Player] = r
	}
	for _, w := range wantResults {
		round := 0
		if w.File == pb {
			round = 1
		}
		g, ok := byKey[strconv.Itoa(round)+":"+w.Player]
		if !ok {
			t.Fatalf("dumped simulate missing round %d player %q", round, w.Player)
		}
		if g.Error != "" || g.Pieces != w.Pieces || g.Lines != w.Lines || g.GS != w.GS || g.GR != w.GR || g.GA != w.GA || g.Reason != w.Reason || g.Frames != w.Frames {
			t.Fatalf("dumped simulate %q mismatch:\n got %+v\nwant %+v", w.Player, g, w)
		}
	}
}

func TestServerComposeCloneEditErrors(t *testing.T) {
	pa, _ := composeFixtures(t)
	single := testReplay(t)
	responses := runTestServer(t,
		`{"command":"hello","data":{"version":1}}`,
		`{"command":"load","data":{"path":`+strconv.Quote(pa)+`}}`,
		`{"command":"load","data":{"path":`+strconv.Quote(single)+`}}`,
		`{"command":"create_replay","data":{"id":"clone1","source_id":"r1"}}`,
		`{"command":"remove_round","data":{"id":"clone1","round":0}}`,
		`{"command":"replace_round","data":{"id":"clone1","round":0,"source_id":"r1","source_round":1}}`,
		`{"command":"create_replay","data":{"id":"clone1"}}`,
		`{"command":"create_replay","data":{"id":"empty1"}}`,
		`{"command":"dump_replay","data":{"id":"empty1"}}`,
		`{"command":"merge_round","data":{"id":"clone1","source_id":"r2","round":0}}`,
		`{"command":"merge_round","data":{"id":"r1","source_id":"r1","round":0}}`,
		`{"command":"edit_leaderboard","data":{"id":"r1","player":"alice","wins":1}}`,
		`{"command":"show_leaderboard","data":{"id":"r1"}}`,
		`{"command":"edit_leaderboard","data":{"id":"clone1","player":"nobody","username":"x"}}`,
		`{"command":"swap_players","data":{"id":"clone1","round":0,"from":0,"to":5}}`,
		`{"command":"ping","data":{}}`,
	)
	want := []string{"hello", "load", "load", "create_replay", "remove_round", "replace_round", "error", "create_replay", "error", "error", "error", "error", "show_leaderboard", "error", "error", "pong"}
	if len(responses) != len(want) {
		t.Fatalf("responses = %d, want %d", len(responses), len(want))
	}
	for i, command := range want {
		if responses[i].Command != command {
			t.Fatalf("response %d = %q, want %q (%s)", i, responses[i].Command, command, responses[i].Data)
		}
	}
	var cloned loadResult
	if err := json.Unmarshal(responses[3].Data, &cloned); err != nil {
		t.Fatal(err)
	}
	if cloned.ID != "clone1" || cloned.Rounds != 2 {
		t.Fatalf("clone create = %+v", cloned)
	}
	var afterRemove loadResult
	if err := json.Unmarshal(responses[4].Data, &afterRemove); err != nil {
		t.Fatal(err)
	}
	if afterRemove.Rounds != 1 {
		t.Fatalf("after remove rounds = %d", afterRemove.Rounds)
	}
	if got := wireErrorMessage(t, responses[8]); got != "dump_replay: no rounds to dump" {
		t.Fatalf("empty dump message = %q", got)
	}
	loaded := lbEntry(t, responses[12], "alice")
	if loaded["wins"] != float64(7) {
		t.Fatalf("loaded file leaderboard wins = %v, want recorded 7 (no recalc without compose)", loaded["wins"])
	}
}

func wireErrorMessage(t *testing.T, res wireResponse) string {
	t.Helper()
	var e struct {
		Request string `json:"request"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(res.Data, &e); err != nil {
		t.Fatal(err)
	}
	return e.Message
}

func TestServerHelloListsCommands(t *testing.T) {
	responses := runTestServer(t, `{"command":"hello","data":{"version":1}}`)
	if len(responses) != 1 || responses[0].Command != "hello" {
		t.Fatalf("responses = %+v", responses)
	}
	var hello helloResult
	if err := json.Unmarshal(responses[0].Data, &hello); err != nil {
		t.Fatal(err)
	}
	if hello.Version != 1 {
		t.Fatalf("hello version = %d", hello.Version)
	}
	seen := make(map[string]bool)
	for _, c := range hello.Commands {
		seen[c] = true
	}
	for _, want := range []string{"hello", "load", "describe", "simulate", "create_replay", "merge_round", "swap_players", "edit_leaderboard", "dump_replay"} {
		if !seen[want] {
			t.Fatalf("hello commands %v missing %q", hello.Commands, want)
		}
	}
}

func TestServerComposeRequiredFields(t *testing.T) {
	pa, _ := composeFixtures(t)
	responses := runTestServer(t,
		`{"command":"hello","data":{"version":1}}`,
		`{"command":"load","data":{"path":`+strconv.Quote(pa)+`}}`,
		`{"command":"create_replay","data":{"id":"clone1","source_id":"r1"}}`,
		`{"command":"create_replay","data":{"id":"empty1"}}`,
		`{"command":"remove_round","data":{"id":"clone1"}}`,
		`{"command":"move_round","data":{"id":"clone1","from":0}}`,
		`{"command":"swap_players","data":{"id":"clone1","round":0,"from":0}}`,
		`{"command":"merge_round","data":{"id":"clone1","round":0}}`,
		`{"command":"replace_round","data":{"id":"clone1","round":0,"source_id":"r1"}}`,
		`{"command":"remove_round","data":{"id":"empty1","round":0}}`,
		`{"command":"dump_replay","data":{"id":"clone1"}}`,
	)
	want := []string{"hello", "load", "create_replay", "create_replay", "error", "error", "error", "error", "error", "error", "dump_replay"}
	if len(responses) != len(want) {
		t.Fatalf("responses = %d, want %d", len(responses), len(want))
	}
	for i, command := range want {
		if responses[i].Command != command {
			t.Fatalf("response %d = %q, want %q (%s)", i, responses[i].Command, command, responses[i].Data)
		}
	}
	wantMessages := map[int]string{
		4: "remove_round: round is required",
		5: "move_round: to is required",
		6: "swap_players: to is required",
		7: "merge_round: source_id is required",
		8: "replace_round: source_round is required",
		9: "remove_round: round 0 out of range: no rounds",
	}
	for i, wantMessage := range wantMessages {
		if got := wireErrorMessage(t, responses[i]); got != wantMessage {
			t.Fatalf("response %d message = %q, want %q", i, got, wantMessage)
		}
	}
	var dump dumpReplayResult
	if err := json.Unmarshal(responses[10].Data, &dump); err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Replay struct {
			Rounds []json.RawMessage `json:"rounds"`
		} `json:"replay"`
	}
	if err := json.Unmarshal(dump.Replay, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Replay.Rounds) != 2 {
		t.Fatalf("dump rounds after failed edits = %d, want 2 (buffer unchanged)", len(doc.Replay.Rounds))
	}
}

func TestServerDescribeRoundWinner(t *testing.T) {
	pa, _ := composeFixtures(t)
	responses := runTestServer(t,
		`{"command":"hello","data":{"version":1}}`,
		`{"command":"load","data":{"path":`+strconv.Quote(pa)+`}}`,
		`{"command":"describe","data":{"id":"r1"}}`,
		`{"command":"create_replay","data":{"id":"custom_1"}}`,
		`{"command":"merge_round","data":{"id":"custom_1","source_id":"r1","round":1}}`,
		`{"command":"describe","data":{"id":"custom_1"}}`,
		`{"command":"describe","data":{"id":"missing"}}`,
	)
	want := []string{"hello", "load", "describe", "create_replay", "merge_round", "describe", "error"}
	if len(responses) != len(want) {
		t.Fatalf("responses = %d, want %d", len(responses), len(want))
	}
	for i, command := range want {
		if responses[i].Command != command {
			t.Fatalf("response %d = %q, want %q (%s)", i, responses[i].Command, command, responses[i].Data)
		}
	}
	var described loadResult
	if err := json.Unmarshal(responses[2].Data, &described); err != nil {
		t.Fatal(err)
	}
	if len(described.RoundInfo) != 2 {
		t.Fatalf("describe round_info = %+v", described.RoundInfo)
	}
	if got := described.RoundInfo[0].Players[0]; !got.Winner || got.Reason != "winner" || got.Username != "alice" {
		t.Fatalf("round0 player0 = %+v, want alice winner", got)
	}
	if got := described.RoundInfo[0].Players[1]; got.Winner || got.Username != "bob" {
		t.Fatalf("round0 player1 = %+v, want bob non-winner", got)
	}
	var composed loadResult
	if err := json.Unmarshal(responses[5].Data, &composed); err != nil {
		t.Fatal(err)
	}
	if len(composed.RoundInfo) != 1 || len(composed.RoundInfo[0].Players) != 2 {
		t.Fatalf("composed describe = %+v", composed.RoundInfo)
	}
	players := composed.RoundInfo[0].Players
	if players[0].Username != "bob" || !players[0].Winner || players[0].Reason != "winner" {
		t.Fatalf("composed round0 player0 = %+v, want bob winner", players[0])
	}
	if players[1].Username != "alice" || players[1].Winner {
		t.Fatalf("composed round0 player1 = %+v, want alice non-winner", players[1])
	}
}

func TestServerLoadSkipsCreatedIDs(t *testing.T) {
	pa, _ := composeFixtures(t)
	responses := runTestServer(t,
		`{"command":"hello","data":{"version":1}}`,
		`{"command":"create_replay","data":{"id":"r1"}}`,
		`{"command":"load","data":{"path":`+strconv.Quote(pa)+`}}`,
		`{"command":"create_replay","data":{"id":"r2"}}`,
		`{"command":"list","data":{}}`,
	)
	want := []string{"hello", "create_replay", "load", "error", "list"}
	if len(responses) != len(want) {
		t.Fatalf("responses = %d, want %d", len(responses), len(want))
	}
	for i, command := range want {
		if responses[i].Command != command {
			t.Fatalf("response %d = %q, want %q", i, responses[i].Command, command)
		}
	}
	var load loadResult
	if err := json.Unmarshal(responses[2].Data, &load); err != nil {
		t.Fatal(err)
	}
	if load.ID != "r2" {
		t.Fatalf("load id = %q, want r2 (r1 taken by create_replay)", load.ID)
	}
	var list listResult
	if err := json.Unmarshal(responses[4].Data, &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Files) != 2 || list.Files[0].ID != "r1" || list.Files[1].ID != "r2" {
		t.Fatalf("list = %+v", list.Files)
	}
}
