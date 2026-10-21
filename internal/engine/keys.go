package engine

import "fmt"

const (
	KeyLeft      = "moveLeft"
	KeyRight     = "moveRight"
	KeySoftDrop  = "softDrop"
	KeyHardDrop  = "hardDrop"
	KeyRotateCW  = "rotateCW"
	KeyRotateCCW = "rotateCCW"
	KeyRotate180 = "rotate180"
	KeyHold      = "hold"
)

var knownKeys = map[string]struct{}{
	KeyLeft: {}, KeyRight: {}, KeySoftDrop: {}, KeyHardDrop: {},
	KeyRotateCW: {}, KeyRotateCCW: {}, KeyRotate180: {}, KeyHold: {},
}

type KeyQueue struct {
	inputs []Input
	err    error
}

func (q *KeyQueue) Down(key string) { q.add("keydown", key, 0) }

func (q *KeyQueue) DownAt(key string, subframe float64) { q.add("keydown", key, subframe) }

func (q *KeyQueue) Up(key string) { q.add("keyup", key, 0) }

func (q *KeyQueue) UpAt(key string, subframe float64) { q.add("keyup", key, subframe) }

func (q *KeyQueue) Len() int { return len(q.inputs) }

func (q *KeyQueue) Err() error { return q.err }

func (q *KeyQueue) Reset() {
	q.inputs = q.inputs[:0]
	q.err = nil
}

func (q *KeyQueue) Drain() []Input {
	out := q.inputs
	q.inputs = nil
	q.err = nil
	return out
}

func (q *KeyQueue) add(typ, key string, subframe float64) {
	if q.err != nil {
		return
	}
	if _, ok := knownKeys[key]; !ok {
		q.err = fmt.Errorf("engine: unknown key %q", key)
		return
	}
	if subframe < 0 || subframe >= 1 {
		q.err = fmt.Errorf("engine: subframe %v is outside [0,1)", subframe)
		return
	}
	q.inputs = append(q.inputs, Input{Type: typ, Key: key, Subframe: subframe})
}
