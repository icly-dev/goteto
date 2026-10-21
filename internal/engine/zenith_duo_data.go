package engine

type revivePromptSpec struct {
	Rank      string
	ID        string
	Target    int
	Label     string
	LabelType int
	Mods      []string
}

var zenithRevivePrompts = []revivePromptSpec{
	{"F", "combo", 3, "Perform a 3-Combo", 2, nil},
	{"F", "double", 2, "Clear 2 Doubles", 2, nil},
	{"F", "quad", 1, "Clear a Quad", 1, nil},
	{"F", "lines", 6, "Clear 6 Lines", 1, nil},
	{"F", "osingle", 1, "Clear a Single\nusing an O-Piece", 3, nil},
	{"F", "odouble", 1, "Clear a Double\nusing an O-Piece", 3, nil},
	{"F", "szdouble", 1, "Clear a Double\nusing an S or Z-Piece", 3, nil},
	{"F", "ljtriple", 1, "Clear a Triple\nusing an L or J-Piece", 3, nil},
	{"F", "iholdlines", 3, "Clear 3 lines\nwhile holding an I-Piece", 3, []string{"nohold"}},
	{"F", "hold", 8, "Use Hold 8 times", 2, []string{"nohold"}},
	{"F", "rotate", 20, "Rotate 20 times", 2, nil},
	{"F", "singleconsecutive", 2, "Clear 2 Singles in a row", 3, nil},
	{"E", "spin", 1, "Perform any Spin", 2, nil},
	{"E", "tspinsingle", 1, "Clear a T-Spin Single", 2, nil},
	{"E", "tspindouble", 1, "Clear a T-Spin Double", 2, nil},
	{"E", "szspin", 1, "Clear an S/Z-Spin", 1, nil},
	{"E", "ljspin", 1, "Clear an L/J-Spin", 1, nil},
	{"E", "combo", 5, "Perform a 5-Combo", 2, nil},
	{"E", "iflat", 2, "Clear 2 Lines using\nhorizontal I-Pieces", 3, nil},
	{"E", "pieces", 20, "Place 20 pieces", 2, nil},
	{"E", "attack", 6, "Send 6 Attack", 1, nil},
	{"E", "placeoconsecutive", 2, "Place 2 O-Pieces\nin a row", 3, []string{"nohold"}},
	{"E", "norotateclockwise", 12, "Place 12 pieces while only\nrotating counterclockwise", 4, nil},
	{"E", "singlenocombo", 6, "Clear 6 Singles without\nstarting a combo", 3, nil},
	{"D", "double", 4, "Clear 4 Doubles", 2, nil},
	{"D", "spam", 3, "Place 3 pieces in a row\nwithout moving or rotating", 4, nil},
	{"D", "noclear", 14, "Place 14 pieces in a row\nwithout clearing any lines", 4, nil},
	{"D", "szdouble", 2, "Clear 2 Doubles\nusing S or Z-Pieces", 3, nil},
	{"D", "ljtriple", 2, "Clear 2 Triples\nusing L or J-Pieces", 3, nil},
	{"D", "ispinclear", 1, "Clear an I-Spin", 1, nil},
	{"D", "upperhalfquad", 1, "Clear a Quad in the\nupper half of the board", 4, nil},
	{"D", "rotate", 80, "Rotate 80 times", 2, nil},
	{"D", "quadcombo", 1, "Clear a Quad\nwhile on a 2+-Combo", 4, nil},
	{"D", "szsingle", 2, "Clear 2 Singles in a row\nusing S or Z-Pieces", 4, nil},
	{"D", "combonohold", 3, "Perform a 3-Combo\nwithout using Hold", 3, nil},
	{"D", "noclearspin", 3, "Perform 3 Spins\nthat don't clear any lines", 4, nil},
	{"D", "szljspin", 2, "Perform 2\nS/Z/L/J-Spins", 3, nil},
	{"C", "tspintriple", 1, "Clear a T-Spin Triple", 2, nil},
	{"C", "nohold", 25, "Place 25 pieces in a row\nwithout using Hold", 4, []string{"nohold"}},
	{"C", "triple", 3, "Clear 3 Triples", 2, nil},
	{"C", "b2b", 4, "Reach B2B x4", 1, nil},
	{"C", "quadbuckets", 2, "Clear a Quad in\n2 different columns", 3, nil},
	{"C", "holdconsecutive", 12, "Use Hold on\n12 pieces in a row", 3, []string{"nohold"}},
	{"C", "softdrop", 10, "Place 10 pieces without\nreleasing Soft Drop", 4, nil},
	{"C", "top3rows", 3, "Have part of your stack in\nthe top 3 rows for 3 seconds", 4, nil},
	{"C", "linesnoti", 10, "Clear 10 Lines without\nclearing with T or I-pieces", 4, nil},
	{"C", "szspintriple", 1, "Clear an S/Z-Spin Triple", 2, nil},
	{"C", "odoubleconsecutive", 2, "Clear 2 Doubles consecutively\nusing two O-Pieces", 4, []string{"nohold"}},
	{"C", "tspinminiclear", 4, "Clear 4 T-Spin Minis", 2, nil},
	{"C", "attack", 14, "Send 14 Attack", 1, nil},
	{"C", "doublespiece", 3, "Clear 3 Doubles\nwith the same type of piece", 4, nil},
	{"C", "ljgarbage", 1, "Clear Garbage\nusing a L/J-Spin", 3, nil},
	{"C", "szgarbage", 1, "Clear Garbage\nusing a S/Z-Spin", 3, nil},
	{"C", "columnopiece", 3, "Place 3 O-Pieces\nin column 1", 3, nil},
	{"C", "spinclear", 2, "Clear 2 Spins\nin one combo", 3, nil},
	{"C", "iclearspam", 1, "Clear a Single with an I-Piece\nwithout moving or rotating", 4, nil},
	{"C", "holddas", 6, "Place 6 Pieces\nwithout releasing DAS", 3, nil},
	{"B", "oclear", 6, "Clear 6 Lines\nusing O-Pieces", 3, nil},
	{"B", "spinbuckets", 3, "Clear Spin-Clears\nwith 3 different pieces", 3, nil},
	{"B", "quad", 4, "Clear 4 Quads", 1, nil},
	{"B", "spam", 5, "Place 5 pieces in a row\nwithout moving or rotating", 4, nil},
	{"B", "ljspintriple", 1, "Clear an L/J-Spin Triple", 2, nil},
	{"B", "quadconsecutive", 2, "Clear 2 Quads in a row", 2, nil},
	{"B", "singlesonly", 8, "Clear 8 Singles without doing\nother clears or using Hold", 4, nil},
	{"B", "nogarbage", 4, "Have no Garbage Lines on\nyour board for 4 seconds", 4, []string{"duo_reversed"}},
	{"B", "rotate", 300, "Rotate 300 times", 2, nil},
	{"B", "nocancel", 8, "Don't cancel any\ngarbage for 8 seconds", 3, nil},
	{"B", "tspindoubleup", 1, "Clear a T-Spin Double\nwith the Piece pointing up", 4, nil},
	{"B", "oclearspam", 1, "Clear a Double with an O-Piece\nwithout moving or rotating", 4, nil},
	{"B", "tnorotate", 3, "Place 3 T-Pieces\nwithout rotating any", 3, nil},
	{"B", "tspincombo", 1, "Clear a T-Spin Double\nwhile on a 2+-Combo", 3, nil},
	{"A", "combo", 7, "Perform a 7-Combo", 2, nil},
	{"A", "ispindouble", 1, "Clear an I-Spin Double", 2, nil},
	{"A", "szspinconsecutive", 2, "Clear two S/Z-Spin\nDoubles consecutively", 3, nil},
	{"A", "ljspinconsecutive", 2, "Clear two L/J-Spin\nDoubles consecutively", 3, nil},
	{"A", "colorclear", 1, "Perform a Color Clear", 2, nil},
	{"A", "lines", 40, "Clear 40 Lines", 1, nil},
	{"A", "combospin", 4, "Clear 4 Spins\nin one Combo", 3, nil},
	{"A", "tspindtcolumn", 1, "Clear a T-Spin Double/Triple\ncentered in column 1 or 10", 3, nil},
}

type reviveDeck struct {
	F, E, D, C, B, A int
	Order            []string
}

func (d reviveDeck) count(rank string) int {
	switch rank {
	case "F":
		return d.F
	case "E":
		return d.E
	case "D":
		return d.D
	case "C":
		return d.C
	case "B":
		return d.B
	case "A":
		return d.A
	}
	return 0
}

var zenithReviveDecks = []reviveDeck{
	{0, 0, 0, 0, 0, 0, nil},
	{1, 0, 0, 0, 0, 0, nil},
	{2, 0, 0, 0, 0, 0, nil},
	{3, 0, 0, 0, 0, 0, nil},
	{2, 1, 0, 0, 0, 0, nil},
	{1, 2, 0, 0, 0, 0, nil},
	{0, 3, 0, 0, 0, 0, nil},
	{0, 2, 1, 0, 0, 0, nil},
	{0, 1, 2, 0, 0, 0, nil},
	{0, 0, 3, 0, 0, 0, nil},
	{0, 0, 2, 1, 0, 0, nil},
	{0, 0, 1, 2, 0, 0, nil},
	{0, 0, 0, 3, 0, 0, nil},
	{0, 0, 0, 2, 1, 0, nil},
	{0, 0, 0, 1, 2, 0, nil},
	{0, 0, 0, 0, 3, 0, nil},
	{0, 0, 0, 0, 2, 1, nil},
	{0, 0, 0, 0, 1, 2, []string{"A", "B", "A"}},
}

var zenithReviveLevelIncrease = []int{1, 1, 1, 1, 1, 1, 2, 2, 2, 2, 3}
