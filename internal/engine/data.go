package engine

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed data/tetrio.json
var rawData []byte

type shapeData struct {
	W               int        `json:"w"`
	H               int        `json:"h"`
	DX              int        `json:"dx"`
	DY              int        `json:"dy"`
	KicksetSpecial  string     `json:"kickset_special"`
	KicksetOverride string     `json:"kickset_override"`
	DisallowKick    bool       `json:"disallow_kick"`
	Data            [][][2]int `json:"data"`
}

type centerColumn struct {
	Pieces []string `json:"pieces"`
	Rules  [][2]int `json:"rules"`
}

type kickTable struct {
	Kicks             map[string][][2]int  `json:"kicks"`
	IKicks            map[string][][2]int  `json:"i_kicks"`
	I2Kicks           map[string][][2]int  `json:"i2_kicks"`
	I3Kicks           map[string][][2]int  `json:"i3_kicks"`
	L3Kicks           map[string][][2]int  `json:"l3_kicks"`
	I5Kicks           map[string][][2]int  `json:"i5_kicks"`
	OOKicks           map[string][][2]int  `json:"oo_kicks"`
	AdditionalOffsets map[string][4][2]int `json:"additional_offsets"`
	AllowOKick        bool                 `json:"allow_o_kick"`
	SpawnRotation     map[string]int       `json:"spawn_rotation"`
	CenterColumn      *centerColumn        `json:"center_column"`
}

func (kt kickTable) offset(symbol Mino, rotation int) [2]int {
	offsets, ok := kt.AdditionalOffsets[string(symbol)]
	if !ok {
		return [2]int{}
	}
	return offsets[((rotation%4)+4)%4]
}

func (kt kickTable) spawnRotation(symbol Mino) int {
	r, ok := kt.SpawnRotation[string(symbol)]
	if !ok {
		return 0
	}
	return ((r % 4) + 4) % 4
}

// minoKicks applies the per-mino overrides, the I special table and the O-kick gate.
func (kt kickTable) minoKicks(symbol Mino) map[string][][2]int {
	sh := shapeOf(symbol)
	if sh.KicksetOverride != "" {
		kt = kickTableFor(sh.KicksetOverride)
	}
	if sh.DisallowKick && !kt.AllowOKick {
		return nil
	}
	if sh.KicksetSpecial == "" {
		return kt.Kicks
	}
	if kicks, ok := kt.specialKicks(sh.KicksetSpecial); ok {
		return kicks
	}
	return kt.Kicks
}

// specialKicks returns the piece table, or the shared kicks when it is undefined.
func (kt kickTable) specialKicks(name string) (map[string][][2]int, bool) {
	kicks, ok := map[string]map[string][][2]int{
		"i":  kt.IKicks,
		"i2": kt.I2Kicks,
		"i3": kt.I3Kicks,
		"l3": kt.L3Kicks,
		"i5": kt.I5Kicks,
		"oo": kt.OOKicks,
	}[name]
	return kicks, ok && kicks != nil
}

type spinRule struct {
	Types     []string `json:"types"`
	TypesMini []string `json:"types_mini"`
}

type tetrioData struct {
	Tetrominoes    map[string]shapeData        `json:"tetrominoes"`
	SRS            kickTable                   `json:"srs"`
	SRSPlus        kickTable                   `json:"srsplus"`
	SRSX           kickTable                   `json:"srsx"`
	TetraX         kickTable                   `json:"tetrax"`
	NRS            kickTable                   `json:"nrs"`
	ARS            kickTable                   `json:"ars"`
	ASC            kickTable                   `json:"asc"`
	None           kickTable                   `json:"none"`
	CornerTable    map[string][][][]int        `json:"cornerTable"`
	SpinbonusRules map[string]spinRule         `json:"spinbonusRules"`
	Minotypes      []string                    `json:"minotypes"`
	LonelyPieces   []string                    `json:"lonelypieces"`
	Finesse        map[string]map[string][]int `json:"finesse"`
}

var data = mustLoadData()

// kickTableFor returns the kick table for a client kickset name. Unknown or
// missing names fall back to SRS+ like the client does.
func kickTableFor(name string) kickTable {
	switch name {
	case "SRS":
		return data.SRS
	case "SRS-X":
		return data.SRSX
	case "TETRA-X":
		return data.TetraX
	case "NRS":
		return data.NRS
	case "ARS":
		return data.ARS
	case "ASC":
		return data.ASC
	case "none":
		return data.None
	default:
		return data.SRSPlus
	}
}

func mustLoadData() *tetrioData {
	var d tetrioData
	if err := json.Unmarshal(rawData, &d); err != nil {
		panic(fmt.Sprintf("engine: bad embedded data: %v", err))
	}
	return &d
}

// Mino is a piece name or a board tile kind.
type Mino string

const (
	MinoI       Mino = "i"
	MinoJ       Mino = "j"
	MinoL       Mino = "l"
	MinoO       Mino = "o"
	MinoS       Mino = "s"
	MinoT       Mino = "t"
	MinoI1      Mino = "i1"
	MinoI2      Mino = "i2"
	MinoI3      Mino = "i3"
	MinoL3      Mino = "l3"
	MinoI5      Mino = "i5"
	MinoOO      Mino = "oo"
	MinoZ       Mino = "z"
	MinoGarbage Mino = "garbage"
	MinoBomb    Mino = "bomb"
)

var bagOrder = minoSequence(data.Minotypes)

var lonelyOrder = minoSequence(data.LonelyPieces)

func minoSequence(names []string) []Mino {
	minos := make([]Mino, len(names))
	for i, name := range names {
		minos[i] = Mino(name)
	}
	return minos
}

// ShapeDX is the client matrix-origin offset for a mino; the client stores
// falling.x at the unshifted origin while our piece.x subtracts it.
func ShapeDX(m Mino) int {
	s, ok := shapeDataFor(m)
	if !ok {
		return 0
	}
	return s.DX
}

func shapeOf(m Mino) shapeData {
	s, ok := data.Tetrominoes[string(m)]
	if !ok {
		panic("engine: no shape for " + string(m))
	}
	return s
}

// rotation returns the blocks for a rotation state, normalized to 0..3.
func (s shapeData) rotation(r int) [][2]int {
	r = ((r % 4) + 4) % 4
	return s.Data[r]
}
