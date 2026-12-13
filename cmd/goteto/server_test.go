package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

type wireResponse struct {
	Command string          `json:"command"`
	Data    json.RawMessage `json:"data"`
}

func testReplay(t *testing.T) string {
	t.Helper()
	doc := `{
		"id": "test",
		"gamemode": "versus",
		"ts": "2025-01-01T00:00:00Z",
		"version": 1,
		"users": [{"_id": "u1", "username": "alice"}],
		"replay": {
			"frames": 5,
			"events": [
				{"frame": 0, "type": "start"},
				{"frame": 0, "type": "keydown", "data": {"key": "moveLeft", "subframe": 0}},
				{"frame": 2, "type": "keyup", "data": {"key": "moveLeft", "subframe": 0}}
			],
			"options": {"seed": 1},
			"results": {}
		}
	}`
	path := filepath.Join(t.TempDir(), "test.ttr")
	if err := os.WriteFile(path, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func runTestServer(t *testing.T, lines ...string) []wireResponse {
	t.Helper()
	var out bytes.Buffer
	if err := runServer(strings.NewReader(strings.Join(lines, "\n")), &out); err != nil {
		t.Fatal(err)
	}
	var responses []wireResponse
	for _, line := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		if line == "" {
			continue
		}
		var resp wireResponse
		if err := json.Unmarshal([]byte(line), &resp); err != nil {
			t.Fatalf("decode response %q: %v", line, err)
		}
		responses = append(responses, resp)
	}
	return responses
}

func TestServerLoadInspectStreamSimulate(t *testing.T) {
	path := testReplay(t)
	quoted := strconv.Quote(path)
	responses := runTestServer(t,
		`{"command":"hello","data":{"version":1}}`,
		`{"command":"load","data":{"path":`+quoted+`}}`,
		`{"command":"inspect","data":{"id":"r1","round":0,"player":"alice","frame":0,"to":1}}`,
		`{"command":"stream","data":{"id":"r1","round":0,"player":"alice","frame":0,"to":1}}`,
		`{"command":"simulate","data":{"id":"r1","round":0,"player":"alice"}}`,
		`{"command":"summary","data":{"id":"r1","player":"alice"}}`,
		`{"command":"list","data":{}}`,
		`{"command":"unload","data":{"id":"r1"}}`,
		`{"command":"ping","data":{}}`,
	)

	want := []string{"hello", "load", "inspect", "frame", "frame", "stream", "simulate", "summary", "list", "unload", "pong"}
	if len(responses) != len(want) {
		t.Fatalf("responses = %d, want %d: %+v", len(responses), len(want), responses)
	}
	for i, command := range want {
		if responses[i].Command != command {
			t.Fatalf("response %d = %q, want %q", i, responses[i].Command, command)
		}
	}

	var load loadResult
	if err := json.Unmarshal(responses[1].Data, &load); err != nil {
		t.Fatal(err)
	}
	if load.ID != "r1" || load.Rounds != 1 || load.Players != 1 {
		t.Fatalf("load = %+v", load)
	}

	var inspect inspectResult
	if err := json.Unmarshal(responses[2].Data, &inspect); err != nil {
		t.Fatal(err)
	}
	if inspect.Player != "alice" || len(inspect.Frames) != 2 {
		t.Fatalf("inspect = %+v", inspect)
	}
	if inspect.ID != "r1" {
		t.Fatalf("inspect id = %q, want r1", inspect.ID)
	}
	if inspect.Frames[0].Attacks == nil {
		t.Fatal("inspect attacks is nil, want an empty array")
	}

	var streamEnd streamResult
	if err := json.Unmarshal(responses[5].Data, &streamEnd); err != nil {
		t.Fatal(err)
	}
	if !streamEnd.Done || streamEnd.From != 0 || streamEnd.To != 1 {
		t.Fatalf("stream end = %+v", streamEnd)
	}
	if streamEnd.ID != "r1" {
		t.Fatalf("stream id = %q, want r1", streamEnd.ID)
	}

	var simulation simulateResponse
	if err := json.Unmarshal(responses[6].Data, &simulation); err != nil {
		t.Fatal(err)
	}
	if len(simulation.Results) != 1 || simulation.Summary.Players != 1 || simulation.Summary.Errors != 0 {
		t.Fatalf("simulate = %+v", simulation)
	}
	if simulation.ID != "r1" {
		t.Fatalf("simulate id = %q, want r1", simulation.ID)
	}

	var summary summaryResponse
	if err := json.Unmarshal(responses[7].Data, &summary); err != nil {
		t.Fatal(err)
	}
	if len(summary.Players) != 1 || summary.Players[0].Username != "alice" {
		t.Fatalf("summary = %+v", summary)
	}
	if summary.ID != "r1" {
		t.Fatalf("summary id = %q, want r1", summary.ID)
	}
	if summary.Players[0].Total.Frames != 5 || len(summary.Players[0].Rounds) != 1 {
		t.Fatalf("summary totals = %+v", summary.Players[0])
	}

	var list listResult
	if err := json.Unmarshal(responses[8].Data, &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Files) != 1 || list.Files[0].ID != "r1" {
		t.Fatalf("list = %+v", list)
	}
}

func TestRatesMatchClient(t *testing.T) {
	seconds, apm, pps, vs := rates(1614, 121, 125, 17)
	if seconds != 26.9 {
		t.Fatalf("seconds = %v, want 26.9", seconds)
	}
	if diff := apm - 278.8104089219331; diff > 1e-9 || diff < -1e-9 {
		t.Fatalf("apm = %v", apm)
	}
	if diff := pps - 4.4981412639405205; diff > 1e-9 || diff < -1e-9 {
		t.Fatalf("pps = %v", pps)
	}
	if diff := vs - 527.8810408921934; diff > 1e-9 || diff < -1e-9 {
		t.Fatalf("vs = %v", vs)
	}
}

func TestServerLoadsMultipleFiles(t *testing.T) {
	path := testReplay(t)
	quoted := strconv.Quote(path)
	responses := runTestServer(t,
		`{"command":"hello","data":{"version":1}}`,
		`{"command":"load","data":{"path":`+quoted+`}}`,
		`{"command":"load","data":{"path":`+quoted+`}}`,
		`{"command":"list","data":{}}`,
		`{"command":"unload","data":{"id":"r1"}}`,
		`{"command":"list","data":{}}`,
	)
	if len(responses) != 6 {
		t.Fatalf("responses = %d, want 6", len(responses))
	}
	var first, second loadResult
	if err := json.Unmarshal(responses[1].Data, &first); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(responses[2].Data, &second); err != nil {
		t.Fatal(err)
	}
	if first.ID != "r1" || second.ID != "r2" {
		t.Fatalf("ids = %q, %q", first.ID, second.ID)
	}
	var list listResult
	if err := json.Unmarshal(responses[3].Data, &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Files) != 2 {
		t.Fatalf("list = %+v", list)
	}
	if err := json.Unmarshal(responses[5].Data, &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Files) != 1 || list.Files[0].ID != "r2" {
		t.Fatalf("list after unload = %+v", list)
	}
}

func TestServerErrorsDoNotStop(t *testing.T) {
	responses := runTestServer(t,
		`{"command":"hello","data":{"version":1}}`,
		`not json`,
		`{"command":"inspect","data":{"id":"missing"}}`,
		`{"command":"wat","data":{}}`,
		`{"command":"ping","data":{}}`,
	)
	want := []string{"hello", "error", "error", "error", "pong"}
	if len(responses) != len(want) {
		t.Fatalf("responses = %d, want %d", len(responses), len(want))
	}
	for i, command := range want {
		if responses[i].Command != command {
			t.Fatalf("response %d = %q, want %q", i, responses[i].Command, command)
		}
	}
}

func TestServerStreamDefaultsToLastFrame(t *testing.T) {
	path := testReplay(t)
	responses := runTestServer(t,
		`{"command":"hello","data":{"version":1}}`,
		`{"command":"load","data":{"path":`+strconv.Quote(path)+`}}`,
		`{"command":"stream","data":{"id":"r1","round":0,"player":"alice","frame":3}}`,
	)
	var streamEnd streamResult
	if err := json.Unmarshal(responses[len(responses)-1].Data, &streamEnd); err != nil {
		t.Fatal(err)
	}
	if streamEnd.To != 5 {
		t.Fatalf("stream to = %d, want 5", streamEnd.To)
	}
	if got := len(responses) - 3; got != 3 {
		t.Fatalf("frame responses = %d, want 3", got)
	}
}

func TestServerProtocolHandshake(t *testing.T) {
	path := testReplay(t)
	quoted := strconv.Quote(path)
	responses := runTestServer(t,
		`{"command":"ping","data":{}}`,
		`{"command":"load","data":{"path":`+quoted+`}}`,
		`{"command":"hello","data":{}}`,
		`{"command":"hello","data":{"version":2}}`,
		`{"command":"hello","data":{"version":0}}`,
		`{"command":"hello","data":{"version":"1"}}`,
		`{"command":"ping","data":{}}`,
		`{"command":"hello","data":{"version":1}}`,
		`{"command":"hello","data":{"version":1}}`,
		`{"command":"hello","data":{"version":2}}`,
		`{"command":"ping","data":{}}`,
		`{"command":"load","data":{"path":`+quoted+`}}`,
	)
	want := []string{"error", "error", "error", "error", "error", "error", "error", "hello", "hello", "error", "pong", "load"}
	if len(responses) != len(want) {
		t.Fatalf("responses = %d, want %d: %+v", len(responses), len(want), responses)
	}
	for i, command := range want {
		if responses[i].Command != command {
			t.Fatalf("response %d = %q, want %q", i, responses[i].Command, command)
		}
	}
	type wireError struct {
		Request string `json:"request"`
		Message string `json:"message"`
	}
	var loadErr wireError
	if err := json.Unmarshal(responses[1].Data, &loadErr); err != nil {
		t.Fatal(err)
	}
	if loadErr.Request != "load" {
		t.Fatalf("pre-hello load error request = %q, want load", loadErr.Request)
	}
	var hello struct {
		Version int `json:"version"`
	}
	if err := json.Unmarshal(responses[7].Data, &hello); err != nil {
		t.Fatal(err)
	}
	if hello.Version != 1 {
		t.Fatalf("hello version = %d, want 1", hello.Version)
	}
	var load loadResult
	if err := json.Unmarshal(responses[11].Data, &load); err != nil {
		t.Fatal(err)
	}
	if load.ID != "r1" {
		t.Fatalf("load id = %q, want r1: the pre-hello load must not have run", load.ID)
	}
}
