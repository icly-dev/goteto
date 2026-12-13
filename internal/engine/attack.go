package engine

type AttackKind string

const (
	AttackNormal   AttackKind = "normal"
	AttackSurge    AttackKind = "surge"
	AttackAllClear AttackKind = "allclear"
)

// Amount is post-multiplier (AttackNormal: also Special, cap, zenith mods).
type AttackPacket struct {
	Kind     AttackKind `json:"kind"`
	Amount   int        `json:"amount"`
	Canceled int        `json:"canceled"`
	Sent     int        `json:"sent"`
}

// Raw fields are before the garbage multiplier; packets hold post-multiplier amounts.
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

// SetAttackSink runs synchronously inside Tick, only with HasGarbage and packets.
func (e *Engine) SetAttackSink(fn func(AttackEvent)) { e.attackSink = fn }
