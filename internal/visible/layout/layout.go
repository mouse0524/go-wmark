package layout

type GridLayout int

const (
	Grid1 GridLayout = iota
	Grid2
	Grid4
	Grid9
	Grid16
	Grid25
	GridTile
)

type Point struct {
	X, Y int
}

func (g GridLayout) IsTile() bool {
	return g == GridTile
}

func (g GridLayout) String() string {
	switch g {
	case Grid1:
		return "1"
	case Grid2:
		return "2"
	case Grid4:
		return "4"
	case Grid9:
		return "9"
	case Grid16:
		return "16"
	case Grid25:
		return "25"
	case GridTile:
		return "tile"
	default:
		return "9"
	}
}
