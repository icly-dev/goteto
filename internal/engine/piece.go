package engine

import (
	"fmt"
	"math"
)

type piece struct {
	symbol   Mino
	shape    shapeData
	x        int
	y        float64
	rotation int

	locking        float64
	lockResets     int
	rotResets      int
	safeLock       int
	highestY       int
	irs            int
	ihs            bool
	totalRotations int
	keys           int
}

func newPiece(symbol Mino, boardWidth, boardHeight int, kt kickTable) *piece {
	s := shapeOf(symbol)
	rotation := kt.spawnRotation(symbol)
	off := kt.offset(symbol, rotation)
	return &piece{
		symbol:   symbol,
		shape:    s,
		x:        int(math.Ceil(float64(boardWidth)/2)) - 1 - s.DX + off[0],
		y:        float64(boardHeight) + 2.04 - float64(off[1]),
		rotation: rotation,
		highestY: boardHeight + 2,
	}
}

func (p *piece) blocks() [][2]int { return p.shape.rotation(p.rotation) }

func (s shapeData) cellRow(y float64, by int) int {
	return int(math.Floor(y)) + s.DY - 1 - by
}

func (p *piece) absoluteAt(x int, y float64, rotation int) [][2]int {
	blocks := p.shape.rotation(rotation)
	out := make([][2]int, len(blocks))
	for i, b := range blocks {
		out[i] = [2]int{x + b[0], p.shape.cellRow(y, b[1])}
	}
	return out
}

func (p *piece) absolute() [][2]int { return p.absoluteAt(p.x, p.y, p.rotation) }

type kickResult struct {
	x, y   float64
	dx, dy int
	id     string
	index  int
	kicked bool
	ok     bool
}

// performKick applies the per-rotation additional offsets of NRS, ARS and ASC.
func performKick(kt kickTable, symbol Mino, locX int, locY float64, dxOff, dyOff int, maxMovement bool, blocks [][2]int, start, end int, b *board) kickResult {
	start = ((start % 4) + 4) % 4
	end = ((end % 4) + 4) % 4

	shape := shapeOf(symbol)
	initial := make([][2]int, len(blocks))
	y0 := locY - float64(dyOff)
	for i, bl := range blocks {
		initial[i] = [2]int{locX + dxOff + bl[0], shape.cellRow(y0, bl[1])}
	}
	if b.legal(initial) {
		return kickResult{x: float64(locX + dxOff), y: locY - float64(dyOff), id: "00", ok: true}
	}

	kickset := kt.minoKicks(symbol)
	if kickset == nil {
		return kickResult{}
	}
	kickID := fmt.Sprintf("%d%d", start, end)
	table, found := kickset[kickID]
	if !found {
		return kickResult{}
	}

	for i, k := range table {
		kx, ky := k[0], k[1]
		var ny float64
		if maxMovement {
			ny = locY - float64(ky) - float64(dyOff)
		} else {
			ny = math.Ceil(locY) - 0.1 - float64(ky) - float64(dyOff)
		}
		test := make([][2]int, len(blocks))
		for j, bl := range blocks {
			test[j] = [2]int{locX + dxOff + kx + bl[0], shape.cellRow(ny, bl[1])}
		}
		if !b.legal(test) {
			continue
		}
		if kt.centerColumnRejects(symbol, start, locX, locY, b) {
			continue
		}
		return kickResult{
			x:      float64(locX + dxOff + kx),
			y:      ny,
			dx:     kx,
			dy:     ky,
			id:     kickID,
			index:  i,
			kicked: true,
			ok:     true,
		}
	}
	return kickResult{}
}

// centerColumnRejects drops a kick that leaves the piece's own center column occupied.
func (kt kickTable) centerColumnRejects(symbol Mino, fromRot, locX int, locY float64, b *board) bool {
	cc := kt.CenterColumn
	if cc == nil {
		return false
	}
	found := false
	for _, name := range cc.Pieces {
		if name == string(symbol) {
			found = true
			break
		}
	}
	if !found {
		return false
	}
	fromOff := kt.offset(symbol, fromRot)
	top := b.fullHeight() - 1
	shapeDX := shapeOf(symbol).DX
	for _, rule := range cc.Rules {
		ex, sy := rule[0], rule[1]
		col := locX + shapeDX - fromOff[0] + ex
		row := top - int(math.Ceil(float64(top+1)-locY-float64(fromOff[1])+float64(sy)))
		if !b.occupied(col, row) {
			continue
		}
		if ex == 0 {
			return true
		}
		return false
	}
	return false
}
