package engine

// tile is one board cell. Connections are only needed for rendering; they do
// not affect simulation.
type tile struct {
	mino Mino
}

type board struct {
	width  int
	height int
	buffer int
	state  [][]*tile
}

func newBoard(width, height, buffer int) *board {
	b := &board{width: width, height: height, buffer: buffer}
	b.reset()
	return b
}

func (b *board) fullHeight() int { return b.height + b.buffer }

func (b *board) destroy() { b.reset() }

func (b *board) reset() {
	b.state = make([][]*tile, b.fullHeight())
	for y := range b.state {
		b.state[y] = make([]*tile, b.width)
	}
}

// occupied reports whether a cell is outside the board or filled. Row 0 is the
// bottom of the board, so pieces fall toward lower indices.
func (b *board) occupied(x, y int) bool {
	return x < 0 || y < 0 || x >= b.width || y >= b.fullHeight() || b.state[y][x] != nil
}

func (b *board) legal(blocks [][2]int) bool {
	for _, p := range blocks {
		if b.occupied(p[0], p[1]) {
			return false
		}
	}
	return true
}

func (b *board) add(mino Mino, blocks [][2]int) {
	for _, p := range blocks {
		if p[0] < 0 || p[0] >= b.width || p[1] < 0 || p[1] >= b.fullHeight() {
			continue
		}
		b.state[p[1]][p[0]] = &tile{mino: mino}
	}
}

// clearLines removes full rows and returns how many were cleared and how many
// of those contained garbage.
func (b *board) clearLines() (lines, garbageCleared int) {
	var cleared []int
	for y := 0; y < b.fullHeight(); y++ {
		full := true
		hasGarbage := false
		for x := 0; x < b.width; x++ {
			t := b.state[y][x]
			if t == nil || t.mino == MinoBomb {
				full = false
				break
			}
			if t.mino == MinoGarbage {
				hasGarbage = true
			}
		}
		if full {
			cleared = append(cleared, y)
			if hasGarbage {
				garbageCleared++
			}
		}
	}
	for i := len(cleared) - 1; i >= 0; i-- {
		y := cleared[i]
		b.state = append(b.state[:y], b.state[y+1:]...)
		b.state = append(b.state, make([]*tile, b.width))
	}
	return len(cleared), garbageCleared
}

func (b *board) perfectClear() bool {
	for y := 0; y < b.fullHeight(); y++ {
		for x := 0; x < b.width; x++ {
			if b.state[y][x] != nil {
				return false
			}
		}
	}
	return true
}

// explodeBombs turns bomb cells below a placed block into ordinary garbage,
// mirroring the client's bomb detonation on placement.
func (b *board) explodeBombs(blocks [][2]int) {
	for _, p := range blocks {
		x := p[0]
		for y := p[1] - 1; y >= 0; y-- {
			t := b.state[y][x]
			if t == nil || t.mino != MinoBomb {
				break
			}
			b.state[y][x] = &tile{mino: MinoGarbage}
		}
	}
}

func (b *board) insertGarbage(amount int, holes []int, bombs bool, position string) {
	if amount <= 0 {
		return
	}
	rows := make([][]*tile, amount)
	for y := 0; y < amount; y++ {
		row := make([]*tile, b.width)
		for x := range row {
			row[x] = &tile{mino: MinoGarbage}
		}
		for _, hole := range holes {
			if hole < 0 || hole >= b.width {
				continue
			}
			// A bombs row has no empty cell; its gbd hole columns clear only when a
			// piece detonates them.
			if bombs {
				row[hole] = &tile{mino: MinoBomb}
				continue
			}
			row[hole] = nil
		}
		rows[y] = row
	}
	if bombs && position == "aboveUnclearable" {
		position = "abovePerma"
	}
	at := 0
	switch position {
	case "aboveStack":
		at = b.highestRow(func(t *tile) bool { return t != nil }) + 1
	case "abovePerma":
		at = b.highestFullBombRow() + 1
	case "bottom":
		at = 0
	default:
		at = b.highestRow(func(t *tile) bool { return t != nil && t.mino == MinoBomb }) + 1
	}
	if at < 0 {
		at = 0
	}
	if at > b.fullHeight() {
		at = b.fullHeight()
	}
	state := make([][]*tile, 0, len(b.state)+amount)
	state = append(state, b.state[:at]...)
	state = append(state, rows...)
	state = append(state, b.state[at:]...)
	if len(state) > b.fullHeight() {
		state = state[:b.fullHeight()]
	}
	b.state = state
}

func (b *board) pushPermaGarbage(holes []int) {
	row := make([]*tile, b.width)
	for x := range row {
		row[x] = &tile{mino: MinoBomb}
	}
	for _, hole := range holes {
		if hole >= 0 && hole < b.width {
			row[hole] = nil
		}
	}
	state := make([][]*tile, 0, len(b.state)+1)
	state = append(state, row)
	state = append(state, b.state...)
	if len(state) > b.fullHeight() {
		state = state[:b.fullHeight()]
	}
	b.state = state
}

// pushWoundRow puts a clearable hole row above the highest perma row and drops the top.
func (b *board) pushWoundRow(holes []int) *tile {
	row := make([]*tile, b.width)
	for x := range row {
		row[x] = &tile{mino: MinoBomb}
	}
	var first *tile
	for _, hole := range holes {
		if hole < 0 || hole >= b.width {
			continue
		}
		row[hole] = &tile{mino: MinoGarbage}
		if first == nil {
			first = row[hole]
		}
	}
	at := b.highestFullBombRow() + 1
	if at < 0 {
		at = 0
	}
	if at > b.fullHeight() {
		at = b.fullHeight()
	}
	state := make([][]*tile, 0, len(b.state)+1)
	state = append(state, b.state[:at]...)
	state = append(state, row)
	state = append(state, b.state[at:]...)
	if len(state) > b.fullHeight() {
		state = state[:b.fullHeight()]
	}
	b.state = state
	return first
}

func (b *board) hasTile(t *tile) bool {
	if t == nil {
		return false
	}
	for y := range b.state {
		for _, cell := range b.state[y] {
			if cell == t {
				return true
			}
		}
	}
	return false
}

// resolveWound empties the row's clearable cells and makes the rest clearable.
func (b *board) resolveWound(hole *tile) {
	if hole == nil {
		return
	}
	for y := range b.state {
		found := false
		for _, cell := range b.state[y] {
			if cell == hole {
				found = true
				break
			}
		}
		if !found {
			continue
		}
		for x := range b.state[y] {
			if cell := b.state[y][x]; cell != nil && cell.mino == MinoGarbage {
				b.state[y][x] = nil
				continue
			}
			b.state[y][x] = &tile{mino: MinoGarbage}
		}
		return
	}
}

func (b *board) highestFullBombRow() int {
	for y := b.fullHeight() - 1; y >= 0; y-- {
		full := true
		for _, t := range b.state[y] {
			if t == nil || t.mino != MinoBomb {
				full = false
				break
			}
		}
		if full {
			return y
		}
	}
	return -1
}

// highestRow returns the topmost row (largest y) matching pred, or -1.
func (b *board) highestRow(pred func(*tile) bool) int {
	for y := b.fullHeight() - 1; y >= 0; y-- {
		for _, t := range b.state[y] {
			if pred(t) {
				return y
			}
		}
	}
	return -1
}

func (b *board) garbageRows() int {
	n := 0
	for y := 0; y < b.fullHeight(); y++ {
		for x := 0; x < b.width; x++ {
			if t := b.state[y][x]; t != nil && (t.mino == MinoGarbage || t.mino == MinoBomb) {
				n++
				break
			}
		}
	}
	return n
}

func (b *board) highestLine() int {
	for y := b.fullHeight() - 1; y >= 0; y-- {
		for x := 0; x < b.width; x++ {
			if b.state[y][x] != nil {
				return b.fullHeight() - 1 - y
			}
		}
	}
	return b.fullHeight()
}

func (b *board) countGarbageLinesNoPerma() int {
	n := 0
	for y := 0; y < b.fullHeight(); y++ {
		for x := 0; x < b.width; x++ {
			if t := b.state[y][x]; t != nil && t.mino == MinoGarbage {
				n++
				break
			}
		}
	}
	return n
}

// topRowFull reports whether the highest board row is completely occupied,
// the client's AreWeToppedYet garbage-smash condition.
func (b *board) topRowFull() bool {
	y := b.fullHeight() - 1
	for x := 0; x < b.width; x++ {
		if b.state[y][x] == nil {
			return false
		}
	}
	return true
}

func (b *board) loadMap(raw string) {
	if raw == "" {
		return
	}
	cleaned := make([]byte, 0, len(raw))
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if c == ' ' || c == '\n' || c == '\r' || c == '\t' {
			continue
		}
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		cleaned = append(cleaned, c)
	}
	if m := indexByte(cleaned, '?'); m >= 0 {
		cleaned = cleaned[:m]
	}
	if len(cleaned) == 0 || len(cleaned)%b.width != 0 {
		return
	}
	rows := len(cleaned) / b.width
	if rows > b.fullHeight() {
		return
	}
	top := b.fullHeight() - rows
	for i, c := range cleaned {
		y := b.fullHeight() - 1 - (top + i/b.width)
		x := i % b.width
		switch c {
		case '_', '.':
			b.state[y][x] = nil
		case '#', '@':
			b.state[y][x] = &tile{mino: MinoGarbage}
		case 'i', 'j', 'l', 'o', 's', 't', 'z':
			b.state[y][x] = &tile{mino: Mino(string(c))}
		default:
			return
		}
	}
}

func indexByte(b []byte, c byte) int {
	for i := range b {
		if b[i] == c {
			return i
		}
	}
	return -1
}
