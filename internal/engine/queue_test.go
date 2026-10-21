package engine

import "testing"

func lonelyMinosDrawn(t *testing.T, bagType string, bags int) int {
	t.Helper()
	q := newQueue(7, bagType)
	q.minLen = 0
	q.pieces = nil
	lonely := 0
	for i := 0; i < bags; i++ {
		for _, m := range q.populateBag() {
			for _, candidate := range lonelyOrder {
				if candidate == m {
					lonely++
				}
			}
		}
	}
	return lonely
}

func TestLoneBagDrawsTheLonelyMinos(t *testing.T) {
	cases := []struct {
		bagType string
		perBag  int
	}{
		{"7+1-lone-bag", 1},
		{"7+2-lone-bag", 2},
		{"14+1-lone-bag", 1},
		{"14+2-lone-bag", 2},
	}
	for _, tc := range cases {
		if got, want := lonelyMinosDrawn(t, tc.bagType, 6), 6*tc.perBag; got != want {
			t.Fatalf("%s drew %d lonely minos over 6 bags, want %d", tc.bagType, got, want)
		}
	}
}

func TestStandardBagsDrawNoLonelyMinos(t *testing.T) {
	for _, bagType := range []string{"7-bag", "14-bag", "7+1-bag", "7+2-bag", "total mayhem"} {
		if got := lonelyMinosDrawn(t, bagType, 6); got != 0 {
			t.Fatalf("%s drew %d lonely minos, want none", bagType, got)
		}
	}
}

func TestSevenBagWithOODoublesTheBag(t *testing.T) {
	q := newQueue(7, "7-bag+oo")
	q.minLen = 0
	q.pieces = nil
	bag := q.populateBag()
	if len(bag) != 2*len(bagOrder) {
		t.Fatalf("bag has %d pieces, want %d", len(bag), 2*len(bagOrder))
	}
	seen := map[Mino]int{}
	for _, m := range bag {
		seen[m]++
	}
	for _, m := range bagOrder {
		want := 2
		if m == MinoO {
			want = 1
		}
		if seen[m] != want {
			t.Fatalf("%s appears %d times, want %d", m, seen[m], want)
		}
	}
	if seen[MinoOO] != 1 {
		t.Fatalf("oo appears %d times, want 1", seen[MinoOO])
	}
}
