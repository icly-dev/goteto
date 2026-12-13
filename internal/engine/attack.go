package engine

// AttackKind identifies the part of a lock that generated an attack packet.
type AttackKind string

const (
	AttackNormal   AttackKind = "normal"
	AttackSurge    AttackKind = "surge"
	AttackAllClear AttackKind = "allclear"
)

// AttackPacket is one generated attack packet and what cancellation did to it.
// Amount is after the garbage multiplier, special bonus, and attack cap.
type AttackPacket struct {
	Kind     AttackKind `json:"kind"`
	Amount   int        `json:"amount"`
	Canceled int        `json:"canceled"`
	Sent     int        `json:"sent"`
}

// AttackEvent records one lock's attack pipeline. Raw fields are the values
// before the garbage multiplier; packets hold the post-multiplier amounts.
// Derived totals are intentionally absent.
type AttackEvent struct {
	Frame int      `json:"frame"`
	Piece Mino     `json:"piece"`
	Lines int      `json:"lines"`
	Spin  SpinType `json:"spin"`

	B2BBefore int `json:"b2b_before"`
	B2BAfter  int `json:"b2b_after"`
	Combo     int `json:"combo"`

	Multiplier float64 `json:"multiplier"`
	NormalRaw  float64 `json:"normal_raw"`
	// Special is the flat garbage-clear bonus folded into the normal packet.
	Special     int `json:"special"`
	SurgeRaw    int `json:"surge_raw"`
	AllClearRaw int `json:"allclear_raw"`

	Packets []AttackPacket `json:"packets"`
}

// SetAttackSink installs a callback for every lock that generates attack. The
// sink runs synchronously inside Tick.
func (e *Engine) SetAttackSink(fn func(AttackEvent)) { e.attackSink = fn }
