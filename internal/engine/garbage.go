package engine

import (
	"math"
	"sort"
)

// garbageStatus is the client's per-entry status; only active spawning entries can tank.
type garbageStatus int

const (
	garbageSpawn garbageStatus = iota
	garbageCaution
	garbageDanger
	garbageSleeping
)

type incomingGarbage struct {
	amount     int
	size       int
	cid        int
	gameid     int64
	phase      int
	queued     bool
	active     bool
	status     garbageStatus
	firstCycle bool
	at         int64
	issued     int64
	scheduled  bool
	arrival    bool
	column     int
	hasColumn  bool
}

type scheduledGarbage struct {
	at   int64
	item incomingGarbage
}

type outgoingGarbage struct {
	amount int
	size   int
	column int
	id     int
	holes  []int
}

type garbageQueue struct {
	config garbageConfig

	queue []incomingGarbage
	// hesitated merges attacks from one opponent until the next frame.
	hesitated []incomingGarbage
	rng       *rng

	lastTankTime     int64
	lastColumn       int
	hasLastColumn    bool
	hasChangedColumn bool
	// ahead is the volatile_reversed column register; the row takes the front.
	ahead           []int
	sent            int
	phase           int
	favor           int
	grace           int
	gracestillmessy bool
	board           *board
	stalePieces     *int
	altitude        float64
	windupUntil     int64
	exploding       []scheduledGarbage
}

type garbageConfig struct {
	seed             int64
	boardWidth       int
	speed            int64
	holeSize         int
	capAbsolute      int
	capMax           int
	queue            bool
	openerPhase      int
	specialBonus     bool
	rounding         string
	cancelMultiplier float64
	zenithDuo        bool
	zenithVolatile   bool
	phase            int
	messiness        Messiness
	zenith           bool
	zenithExpert     bool
	zenithMessy      bool
	doublehole       bool
	instant          bool
	mod              string
}

// Messiness controls how garbage holes move.
type Messiness struct {
	Change  float64
	Within  float64
	NoSame  bool
	Timeout int64
	Center  bool
}

func newGarbageQueue(c garbageConfig) *garbageQueue {
	if c.capAbsolute == 0 {
		c.capAbsolute = 1 << 53
	}
	g := &garbageQueue{config: c, rng: newRNG(c.seed), lastColumn: -1, phase: c.phase}
	g.seedReversedMods()
	return g
}

func (g *garbageQueue) seedReversedMods() {
	if !g.config.zenith {
		return
	}
	count := 0
	switch g.config.mod {
	case "allspin_reversed":
		count = 10
	case "invisible_reversed":
		count = 3
	case "volatile_reversed":
		g.seedVolatileAhead()
		return
	default:
		return
	}
	columns := make([]int, g.config.boardWidth)
	for i := range columns {
		columns[i] = i
	}
	for i := len(columns) - 1; i > 0; i-- {
		j := int(g.rng.nextFloat() * float64(i+1))
		columns[i], columns[j] = columns[j], columns[i]
	}
	for i := 0; i < count && len(columns) > 0; i++ {
		column := columns[len(columns)-1]
		columns = columns[:len(columns)-1]
		g.queue = append(g.queue, incomingGarbage{
			amount: 1, size: g.config.holeSize, column: column, hasColumn: true,
			active: true, status: garbageSpawn, firstCycle: true,
		})
	}
}

func (g *garbageQueue) size() int {
	total := 0
	for _, item := range g.queue {
		total += item.amount
	}
	return total
}

func (g *garbageQueue) receive(frame int64, items ...incomingGarbage) {
	if g.config.zenith {
		for _, item := range items {
			if item.amount > 0 {
				g.hesitated = append(g.hesitated, item)
			}
		}
		return
	}
	for _, item := range items {
		g.push(item, frame)
	}
}

// push fixes the entry's delay, starts its status machine and schedules the pump.
func (g *garbageQueue) push(item incomingGarbage, frame int64) {
	if item.amount <= 0 {
		return
	}
	item.queued = g.config.queue
	if item.phase == 0 {
		item.phase = g.phase
	}
	item.status = garbageSpawn
	if item.queued || item.phase >= 1 {
		if item.phase >= 1 {
			item.status = garbageCaution
		}
		if len(g.queue) > 0 && item.queued {
			item.status = garbageSleeping
		}
	}
	item.active = item.cid == 0
	if item.active {
		item.scheduled = true
		item.arrival = true
		item.at = frame + g.config.speed
		item.issued = frame
	}
	g.appendItem(item)
	if g.stalePieces != nil {
		*g.stalePieces = 0
	}
}

func (g *garbageQueue) appendItem(item incomingGarbage) {
	g.queue = append(g.queue, item)
	total := g.size()
	for total > g.config.capAbsolute && len(g.queue) > 0 {
		excess := total - g.config.capAbsolute
		last := &g.queue[len(g.queue)-1]
		if last.amount <= excess {
			total -= last.amount
			g.queue = g.queue[:len(g.queue)-1]
		} else {
			last.amount -= excess
			total -= excess
		}
	}
}

func (g *garbageQueue) drainHesitated(frame int64) ([]incomingGarbage, int) {
	if len(g.hesitated) == 0 {
		return nil, 0
	}
	order := make([]int64, 0, len(g.hesitated))
	sums := make(map[int64]incomingGarbage, len(g.hesitated))
	var anonymous []incomingGarbage
	for _, item := range g.hesitated {
		if item.gameid == 0 {
			anonymous = append(anonymous, item)
			continue
		}
		if merged, ok := sums[item.gameid]; ok {
			merged.amount += item.amount
			sums[item.gameid] = merged
			continue
		}
		order = append(order, item.gameid)
		sums[item.gameid] = item
	}
	g.hesitated = g.hesitated[:0]
	drained := make([]incomingGarbage, 0, len(order)+len(anonymous))
	received := 0
	for _, id := range order {
		drained = append(drained, sums[id])
		received += g.pushHesitated(sums[id], frame)
	}
	for _, item := range anonymous {
		drained = append(drained, item)
		received += g.pushHesitated(item, frame)
	}
	return drained, received
}

func (g *garbageQueue) pushHesitated(item incomingGarbage, frame int64) int {
	if g.config.zenith && item.amount >= g.explodeThreshold() {
		g.explode(item, frame)
		return 0
	}
	g.push(item, frame)
	if item.cid != 0 {
		return 0
	}
	return item.amount
}

func (g *garbageQueue) explodeThreshold() int {
	if g.config.zenithVolatile {
		return 16
	}
	return 8
}

func (g *garbageQueue) explode(item incomingGarbage, frame int64) {
	capacity := 16
	if g.altitude >= 4000 {
		capacity += int((g.altitude - 3500) / 500)
	}
	if g.config.zenithVolatile {
		capacity *= 2
	}
	base := capacity / 4
	remainder := capacity - 4*base
	caps := [4]int{base, base, base, base}
	for i := 0; i < remainder; i++ {
		caps[3-i]++
	}
	parts := make([]incomingGarbage, 0, 4)
	remaining := item.amount
	for i := 0; i < 4 && remaining > 0; i++ {
		amount := caps[i]
		if amount > remaining {
			amount = remaining
		}
		remaining -= amount
		part := item
		part.amount = amount
		parts = append(parts, part)
	}
	spacing := int64(120 + 30*len(parts))
	start := frame
	if g.windupUntil > frame {
		start = g.windupUntil
		g.windupUntil += spacing
	} else {
		g.windupUntil = frame + spacing
	}
	for i, part := range parts {
		at := start + int64(60+30*i)
		g.exploding = append(g.exploding, scheduledGarbage{at: at, item: part})
	}
}

func (g *garbageQueue) processExplode(frame int64) []incomingGarbage {
	if len(g.exploding) == 0 {
		return nil
	}
	rest := make([]scheduledGarbage, 0, len(g.exploding))
	var delivered []incomingGarbage
	for _, s := range g.exploding {
		if s.at <= frame {
			item := s.item
			g.push(item, frame)
			delivered = append(delivered, item)
			continue
		}
		rest = append(rest, s)
	}
	g.exploding = rest
	return delivered
}

func (g *garbageQueue) confirm(cid int, gameid int64, frame int64) int {
	for i := range g.queue {
		if g.queue[i].cid == cid && g.queue[i].gameid == gameid {
			item := &g.queue[i]
			item.scheduled = true
			item.arrival = true
			item.at = frame + g.config.speed
			item.issued = frame
			return item.amount
		}
	}
	return 0
}

// pump advances due status transitions after the frame's lock.
func (g *garbageQueue) pump(frame int64) {
	g.pumpIssuedAfter(frame, math.MinInt64)
}

// pumpIssuedAfter advances only transitions queued after the given frame;
// waiting frames are LIFO.
func (g *garbageQueue) pumpIssuedAfter(frame, after int64) {
	for i := 0; i < len(g.queue); i++ {
		item := &g.queue[i]
		if !item.scheduled || item.at > frame || item.issued <= after {
			continue
		}
		item.scheduled = false
		if item.arrival {
			item.arrival = false
			item.active = true
		}
		g.pumpStatus(i, frame)
	}
}

func (g *garbageQueue) pumpStatus(index int, frame int64) {
	item := &g.queue[index]
	switch item.status {
	case garbageSleeping:
		if item.queued {
			if index == 0 {
				if item.phase >= 1 {
					item.status = garbageCaution
					g.schedule(item, frame)
				} else {
					item.status = garbageSpawn
				}
			}
		} else {
			item.status = garbageCaution
			g.schedule(item, frame)
		}
	case garbageCaution:
		if item.firstCycle {
			item.status = garbageDanger
		}
		g.schedule(item, frame)
	case garbageDanger:
		item.status = garbageSpawn
	}
	item.firstCycle = true
}

func (g *garbageQueue) schedule(item *incomingGarbage, frame int64) {
	item.scheduled = true
	item.arrival = false
	item.at = frame + int64(item.phase)
	item.issued = frame
}

func (g *garbageQueue) columnWidth() int {
	w := g.config.boardWidth - (g.config.holeSize - 1)
	if w < 0 {
		return 0
	}
	return w
}

func (g *garbageQueue) seedVolatileAhead() {
	width := g.columnWidth()
	first := 2 + int(g.rng.nextFloat()*float64(width-4))
	second := 2 + int(g.rng.nextFloat()*float64(width-5))
	if second >= first {
		second++
	}
	g.ahead = []int{first, second}
	g.lastColumn = first
	g.hasLastColumn = true
}

// nextColumn keeps a two-deep register in volatile_reversed rooms and returns the front.
func (g *garbageQueue) nextColumn() int {
	volatile := g.config.zenith && g.config.mod == "volatile_reversed"
	if volatile && len(g.ahead) > 0 {
		g.ahead = g.ahead[1:]
	}
	column := g.chooseColumn()
	if !volatile {
		return column
	}
	g.ahead = append(g.ahead, column)
	g.lastColumn = g.ahead[0]
	g.hasLastColumn = true
	return g.lastColumn
}

func (g *garbageQueue) chooseColumn() int {
	if g.favor != 0 && g.board != nil {
		return g.favouredColumn()
	}
	centerBuffer := 0
	if g.config.messiness.Center {
		centerBuffer = int(float64(g.config.boardWidth)/5 + 0.5)
	}
	width := g.columnWidth()
	var col int
	if g.config.messiness.NoSame && g.hasLastColumn {
		col = centerBuffer + int(g.rng.nextFloat()*float64(width-1-2*centerBuffer))
		if col >= g.lastColumn {
			col++
		}
	} else {
		col = centerBuffer + int(g.rng.nextFloat()*float64(width-2*centerBuffer))
	}
	g.lastColumn = col
	g.hasLastColumn = true
	return col
}

type columnCandidate struct {
	column int
	weight float64
	cum    float64
}

func (g *garbageQueue) lastGarbageHole() int {
	b := g.board
	if b == nil {
		return -1
	}
	height := b.fullHeight()
	lastHole := -1
	for y := 0; y < height; y++ {
		empty := -1
		garbage := false
		for x := 0; x < b.width; x++ {
			t := b.state[y][x]
			if empty == -1 && t == nil {
				empty = x
			}
			if t != nil && t.mino == MinoGarbage {
				garbage = true
			}
		}
		if empty != -1 {
			if garbage {
				lastHole = empty
			}
			break
		}
	}
	return lastHole
}

func (g *garbageQueue) favouredColumn() int {
	b := g.board
	width := b.width
	height := b.fullHeight()
	lastHole := g.lastGarbageHole()
	candidates := make([]columnCandidate, 0, width)
	for x := 0; x < width; x++ {
		top := -1
		for y := height - 1; y >= 0; y-- {
			if b.state[y][x] != nil {
				top = y
				break
			}
		}
		weight := 0.1 * g.rng.nextFloat()
		if top >= 0 {
			distance := 0
			if lastHole != -1 {
				distance = x - lastHole
				if distance < 0 {
					distance = -distance
				}
			}
			weight = float64(top+1+distance*5) + weight
		}
		candidates = append(candidates, columnCandidate{column: x, weight: weight})
	}
	sort.SliceStable(candidates, func(i, j int) bool { return candidates[i].weight < candidates[j].weight })
	centerBuffer := int(float64(width)/5 + 0.5)
	total := 0.0
	for i := range candidates {
		share := 10 + float64(g.favor)
		share += float64(i) * ((20 - 2*(10+float64(g.favor))) / 9)
		if share < 0 {
			share = 0
		}
		if g.config.messiness.NoSame && candidates[i].column == g.lastColumn {
			share = 0
		}
		if g.config.messiness.Center && (candidates[i].column < centerBuffer || candidates[i].column >= g.columnWidth()-centerBuffer) {
			share = 0
		}
		total += float64(share)
		candidates[i].cum = total
	}
	pick := g.rng.nextFloat() * total
	for i := range candidates {
		if candidates[i].cum != 0 && pick <= candidates[i].cum {
			g.lastColumn = candidates[i].column
			g.hasLastColumn = true
			return g.lastColumn
		}
	}
	return 0
}

func (g *garbageQueue) cancelBonus(amount, pieceCount int) int {
	bonus := 0
	currentSize := g.size()
	phase := g.config.openerPhase
	if phase > 0 && pieceCount+1 <= phase && currentSize >= g.sent {
		bonus += amount
	}
	multiplier := g.config.cancelMultiplier
	if g.config.zenithDuo {
		multiplier *= 2
	}
	if multiplier != 1 {
		if extra := g.round(multiplier*float64(amount) - float64(amount)); extra > 0 {
			bonus += extra
		}
	}
	return bonus
}

func (g *garbageQueue) cancelUnits(frame int64, budget int) (int, []outgoingGarbage) {
	var cancelled []outgoingGarbage
	removed := 0
	for budget > 0 && len(g.queue) > 0 {
		removed++
		g.queue[0].amount--
		if len(cancelled) == 0 || cancelled[len(cancelled)-1].id != g.queue[0].cid {
			cancelled = append(cancelled, outgoingGarbage{amount: 1, size: g.queue[0].size, id: g.queue[0].cid})
		} else {
			cancelled[len(cancelled)-1].amount++
		}
		if g.queue[0].amount <= 0 {
			emptiedQueued := g.queue[0].queued
			g.queue = g.queue[1:]
			if emptiedQueued && len(g.queue) > 0 {
				g.pumpStatus(0, frame)
			}
			if g.rng.nextFloat() < g.config.messiness.Change {
				g.nextColumn()
				g.hasChangedColumn = true
			}
		}
		budget--
	}
	return removed, cancelled
}

// rowHoles walks the entry's columns to the wall and back, then applies the
// doublehole rule.
func (g *garbageQueue) rowHoles(column, size int) []int {
	if size < 1 {
		size = 1
	}
	holes := []int{column}
	offset := 0
	for i := 1; i < size; i++ {
		switch {
		case column+offset+1 >= g.config.boardWidth:
			offset = -1
		case offset >= 0:
			offset++
		default:
			offset--
		}
		holes = append(holes, column+offset)
	}
	extra := false
	if g.config.doublehole {
		extra = g.rng.nextFloat() < 0.5
	}
	switch {
	case extra:
		second := int(g.rng.nextFloat() * float64(g.config.boardWidth-1))
		if second >= column {
			second++
		}
		holes = append(holes, second)
	case g.config.mod == "doublehole_reversed":
		holes = g.reversedHoles()
	}
	return holes
}

func (g *garbageQueue) reversedHoles() []int {
	count := 6
	if g.rng.nextFloat() < 0.5 {
		count = 7
	}
	deck := make([]int, g.config.boardWidth)
	for i := range deck {
		deck[i] = i
	}
	deck = g.rng.shuffleInts(deck)
	holes := make([]int, 0, count)
	for i := 0; i < count; i++ {
		holes = append(holes, deck[len(deck)-1-i])
	}
	return holes
}

// tank converts only active spawning entries; the rest stay parked in order.
func (g *garbageQueue) tank(frame int64, cap float64, place func(row outgoingGarbage) bool) []outgoingGarbage {
	change := g.config.messiness.Change
	within := g.config.messiness.Within
	if g.config.zenith && !g.config.zenithMessy && !g.gracestillmessy && g.config.mod != "duo_reversed" {
		change = math.Max(0, change-0.0375*float64(g.grace))
		within = math.Max(0, within-0.015*float64(g.grace))
	}

	if g.config.messiness.Timeout > 0 && !g.hasChangedColumn && frame >= g.lastTankTime+g.config.messiness.Timeout {
		g.nextColumn()
		g.hasChangedColumn = true
	}

	active := make([]incomingGarbage, 0, len(g.queue))
	inactive := make([]incomingGarbage, 0)
	for _, item := range g.queue {
		if item.active && item.status == garbageSpawn {
			active = append(active, item)
		} else {
			inactive = append(inactive, item)
		}
	}
	empty := false
	placed := true
	var res []outgoingGarbage

	lines := int(cap)
	if max := g.config.capMax; max > 0 && lines > max {
		lines = max
	}

	for i := 0; i < lines && len(active) > 0; i++ {
		item := active[0]
		item.amount--
		col := g.lastColumn
		reroll := false
		if item.hasColumn {
			col = item.column
		} else {
			reroll = !g.hasLastColumn
			if !reroll {
				reroll = g.rng.nextFloat() < within && !g.hasChangedColumn
			}
		}
		if reroll {
			if !(g.config.mod == "volatile_reversed" && i == 0 && g.hasLastColumn) {
				col = g.nextColumn()
				g.hasChangedColumn = true
			}
		}
		row := outgoingGarbage{amount: 1, size: item.size, column: col, id: item.cid}
		if g.config.instant {
			row.holes = g.rowHoles(col, item.size)
			if placed && place != nil {
				placed = place(row)
			}
		}
		res = append(res, row)
		g.hasChangedColumn = false
		if item.amount <= 0 {
			active = active[1:]
			empty = true
			if g.rng.nextFloat() < change {
				g.nextColumn()
				g.hasChangedColumn = true
			}
		} else {
			active[0] = item
		}
	}
	g.queue = append(active, inactive...)
	if empty && len(g.queue) > 0 && g.queue[0].queued {
		g.pumpStatus(0, frame)
	}
	if len(res) > 0 {
		g.lastTankTime = frame
	}
	return res
}

// clear drops all pending garbage, matching the client's DestroyBoard on revive.
func (g *garbageQueue) clear() {
	g.queue = nil
	g.hesitated = nil
}

func (g *garbageQueue) round(amount float64) int {
	switch g.config.rounding {
	case "down":
		return int(amount)
	case "rng":
		floor := int(amount)
		if float64(floor) == amount {
			return floor
		}
		if g.rng.nextFloat() < amount-float64(floor) {
			return floor + 1
		}
		return floor
	default:
		return int(amount)
	}
}
