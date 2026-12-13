package sim

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/icly-dev/goteto/internal/replay"
)

func syntheticReplay(frames int) *replay.File {
	p := replay.Player{
		Active:   true,
		Username: "player",
		Replay: replay.Game{
			Frames: frames,
			Options: replay.Options{
				Seed: 7,
				Raw: map[string]json.RawMessage{
					"are":           json.RawMessage(`2`),
					"lineclear_are": json.RawMessage(`2`),
				},
			},
			Events: syntheticEvents(frames),
		},
	}
	return &replay.File{
		TS:     "2025-01-01T00:00:00Z",
		Replay: replay.Data{Rounds: [][]replay.Player{{p}}},
	}
}

func syntheticEvents(frames int) []replay.Event {
	events := []replay.Event{{Frame: 0, Type: "start"}}
	for frame := 0; frame < frames; frame += 10 {
		events = append(events, keyEvent(frame, "keydown", "moveLeft"))
		if frame+2 <= frames {
			events = append(events, keyEvent(frame+2, "keyup", "moveLeft"))
		}
		if frame%20 == 5 {
			events = append(events, keyEvent(frame, "keydown", "hardDrop"))
		}
	}
	return events
}

func keyEvent(frame int, typ, key string) replay.Event {
	data, _ := json.Marshal(replay.KeyData{Key: key})
	return replay.Event{Frame: frame, Type: typ, Data: data}
}

func advance(t *testing.T, r *Runner, frame int) {
	t.Helper()
	for r.Frame() < frame {
		if !r.Step() {
			t.Fatalf("runner stopped at frame %d, want %d", r.Frame(), frame)
		}
	}
}

func TestRunnerSeekMatchesForwardPlay(t *testing.T) {
	f := syntheticReplay(300)

	forward, err := NewRunner(f, 0, "player")
	if err != nil {
		t.Fatal(err)
	}
	advance(t, forward, 170)

	seeked, err := NewRunner(f, 0, "player")
	if err != nil {
		t.Fatal(err)
	}
	if err := seeked.Seek(170); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(forward.View(), seeked.View()) {
		t.Fatal("forward and seeked state differ")
	}
	if !reflect.DeepEqual(forward.Attacks(), seeked.Attacks()) {
		t.Fatal("forward and seeked frame attacks differ")
	}

	if err := seeked.Seek(25); err != nil {
		t.Fatal(err)
	}
	fresh, err := NewRunner(f, 0, "player")
	if err != nil {
		t.Fatal(err)
	}
	advance(t, fresh, 25)
	if !reflect.DeepEqual(fresh.View(), seeked.View()) {
		t.Fatal("backward seek state differs from a fresh run")
	}

	if err := seeked.Seek(290); err != nil {
		t.Fatal(err)
	}
	end, err := NewRunner(f, 0, "player")
	if err != nil {
		t.Fatal(err)
	}
	advance(t, end, 290)
	if !reflect.DeepEqual(end.View(), seeked.View()) {
		t.Fatal("seek across checkpoints differs from a fresh run")
	}
	if !reflect.DeepEqual(end.AllAttacks(), seeked.AllAttacks()) {
		t.Fatal("attack history differs after seeking")
	}
}

func TestRunnerBoundsAndSelection(t *testing.T) {
	f := syntheticReplay(60)
	r, err := NewRunner(f, 0, "player")
	if err != nil {
		t.Fatal(err)
	}
	if r.Frame() != -1 || r.LastFrame() != 60 {
		t.Fatalf("frame=%d last=%d, want -1/60", r.Frame(), r.LastFrame())
	}
	if err := r.Seek(-1); err == nil {
		t.Fatal("negative seek accepted")
	}
	if err := r.Seek(61); err == nil {
		t.Fatal("seek past the last frame accepted")
	}

	two := syntheticReplay(10)
	two.Replay.Rounds[0] = append(two.Replay.Rounds[0], two.Replay.Rounds[0][0])
	two.Replay.Rounds[0][1].Username = "other"
	if _, err := NewRunner(two, 0, ""); err == nil {
		t.Fatal("ambiguous player selection accepted")
	}
	if _, err := NewRunner(two, 0, "other"); err != nil {
		t.Fatal(err)
	}
	if _, err := NewRunner(two, 1, "player"); err == nil {
		t.Fatal("out-of-range round accepted")
	}
}
