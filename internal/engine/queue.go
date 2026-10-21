package engine

// rng is TETR.IO's Park-Miller generator. next must stay in [1, 2147483647).
type rng struct {
	value int64
	index int
}

const (
	rngModulus    int64 = 2147483647
	rngMultiplier int64 = 16807
	rngMaxFloat   int64 = 2147483646
)

func newRNG(seed int64) *rng {
	r := &rng{}
	r.setSeed(seed)
	return r
}

func (r *rng) setSeed(seed int64) {
	v := seed % rngModulus
	if v <= 0 {
		v += rngMaxFloat
	}
	r.value = v
}

func (r *rng) next() int64 {
	r.index++
	r.value = (rngMultiplier * r.value) % rngModulus
	return r.value
}

func (r *rng) nextFloat() float64 {
	return float64(r.next()-1) / float64(rngMaxFloat)
}

func (r *rng) shuffle(a []Mino) []Mino {
	for i := len(a) - 1; i != 0; i-- {
		j := int(r.nextFloat() * float64(i+1))
		a[i], a[j] = a[j], a[i]
	}
	return a
}

func (r *rng) shuffleInts(a []int) []int {
	for i := len(a) - 1; i != 0; i-- {
		j := int(r.nextFloat() * float64(i+1))
		a[i], a[j] = a[j], a[i]
	}
	return a
}

type queue struct {
	rng    *rng
	pieces []Mino
	minLen int

	bagType       string
	lastGenerated int
	bagID         int
	bagEx         []Mino

	owner  *Engine
	seenI5 bool
	noSZO  bool
}

func newQueue(seed int64, bagType string) *queue {
	q := &queue{rng: newRNG(seed), minLen: 14, bagType: bagType, lastGenerated: -1}
	if bagType == "zenith" {
		q.minLen = 6
	}
	q.pieces = q.populateBag()
	q.bagID++
	return q
}

func (q *queue) repopulate() {
	for len(q.pieces) < q.minLen {
		q.pieces = append(q.pieces, q.populateBag()...)
		q.bagID++
	}
}

// populateBag mirrors the client's PopulateBag for one bag of the configured type.
func (q *queue) populateBag() []Mino {
	randMino := func() Mino { return bagOrder[int(q.rng.nextFloat()*float64(len(bagOrder)))] }
	randLonely := func() Mino {
		if len(lonelyOrder) == 0 {
			return randMino()
		}
		return lonelyOrder[int(q.rng.nextFloat()*float64(len(lonelyOrder)))]
	}
	switch q.bagType {
	case "total mayhem":
		bag := make([]Mino, 0, 7)
		for i := 0; i < 7; i++ {
			bag = append(bag, randMino())
		}
		return bag
	case "classic":
		bag := make([]Mino, 0, 7)
		for i := 0; i < 7; i++ {
			n := int(q.rng.nextFloat() * float64(len(bagOrder)+1))
			if n == q.lastGenerated || n >= len(bagOrder) {
				n = int(q.rng.nextFloat() * float64(len(bagOrder)))
			}
			q.lastGenerated = n
			bag = append(bag, bagOrder[n])
		}
		return bag
	case "pairs":
		s := append([]Mino(nil), bagOrder...)
		q.rng.shuffle(s)
		bag := []Mino{s[0], s[0], s[0], s[1], s[1], s[1]}
		return q.rng.shuffle(bag)
	case "14-bag":
		bag := append(append([]Mino(nil), bagOrder...), bagOrder...)
		return q.rng.shuffle(bag)
	case "7+1-bag":
		bag := append(append([]Mino(nil), bagOrder...), randMino())
		return q.rng.shuffle(bag)
	case "7+2-bag":
		bag := append(append([]Mino(nil), bagOrder...), randMino(), randMino())
		return q.rng.shuffle(bag)
	case "7+1-lone-bag":
		bag := append(append([]Mino(nil), bagOrder...), randLonely())
		return q.rng.shuffle(bag)
	case "7+2-lone-bag":
		bag := append(append([]Mino(nil), bagOrder...), randLonely(), randLonely())
		return q.rng.shuffle(bag)
	case "14+1-lone-bag":
		bag := append(append(append([]Mino(nil), bagOrder...), bagOrder...), randLonely())
		return q.rng.shuffle(bag)
	case "14+2-lone-bag":
		bag := append(append(append([]Mino(nil), bagOrder...), bagOrder...), randLonely(), randLonely())
		return q.rng.shuffle(bag)
	case "zenith":
		bag := append([]Mino(nil), bagOrder...)
		q.rng.shuffle(bag)
		streak, scale := q.zenithStreak()
		pick := func(a, b Mino) Mino {
			if q.rng.nextFloat() < 0.5 {
				return a
			}
			return b
		}
		var extras []Mino
		if streak >= 20*scale {
			extras = append(extras, MinoO)
		}
		if streak >= 30*scale {
			extras = append(extras, pick(MinoL, MinoJ))
		}
		if streak >= 40*scale {
			extras = append(extras, pick(MinoS, MinoZ))
		}
		if streak >= 50*scale {
			extras = append(extras, pick(MinoL, MinoJ))
			extras = append(extras, pick(MinoT, MinoI))
		}
		if streak >= 60*scale {
			extras = append(extras, pick(MinoS, MinoZ))
		}
		if len(extras) > 0 {
			q.rng.shuffle(extras)
		}
		bag = append(bag, extras...)
		if streak >= 40 && !q.seenI5 {
			q.seenI5 = true
			bag = append([]Mino{MinoI5}, bag...)
		}
		return bag
	case "7-bag+oo":
		bag := append([]Mino(nil), bagOrder...)
		q.rng.shuffle(bag)
		second := make([]Mino, len(bagOrder))
		for i, m := range bagOrder {
			if m == MinoO {
				second[i] = MinoOO
				continue
			}
			second[i] = m
		}
		q.rng.shuffle(second)
		return append(bag, second...)
	case "7+x-bag":
		extra := 0
		if q.bagID < len(bagExtraCounts) {
			extra = bagExtraCounts[q.bagID]
		}
		if len(q.bagEx) < extra {
			q.bagEx = append([]Mino(nil), bagOrder...)
			q.rng.shuffle(q.bagEx)
		}
		bag := append([]Mino(nil), bagOrder...)
		bag = append(bag, q.bagEx[:extra]...)
		q.bagEx = q.bagEx[extra:]
		return q.rng.shuffle(bag)
	default:
		bag := append([]Mino(nil), bagOrder...)
		return q.rng.shuffle(bag)
	}
}

func (q *queue) zenithStreak() (int, int) {
	if q.owner == nil {
		return 0, 1
	}
	scale := 1
	if q.owner.cfg.ZenithVolatile {
		scale = 2
	}
	return q.owner.cancelStreak, scale
}

// bagExtraCounts is the number of extra pieces in each 7+x-bag bag.
var bagExtraCounts = []int{3, 2, 1, 1}

func (q *queue) next() Mino {
	q.repopulate()
	p := q.pieces[0]
	q.pieces = q.pieces[1:]
	return p
}

// avoidSZO moves s, z and o to the back of the bag once.
func (q *queue) avoidSZO() {
	if !q.noSZO || len(q.pieces) == 0 {
		return
	}
	for i := 0; i < len(q.pieces); i++ {
		switch q.pieces[0] {
		case MinoS, MinoZ, MinoO:
			q.pieces = append(q.pieces[1:], q.pieces[0])
		default:
			return
		}
	}
}

func (q *queue) peek(n int) []Mino {
	q.repopulate()
	if n > len(q.pieces) {
		n = len(q.pieces)
	}
	return q.pieces[:n]
}
