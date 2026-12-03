package aoc

type Direction int

const (
	Top Direction = iota
	Right
	Bottom
	Left
)

func (c Coord) Next(dir Direction) Coord {
	switch dir {
	case Top:
		return Coord{c.X, c.Y - 1}
	case Right:
		return Coord{c.X + 1, c.Y}
	case Bottom:
		return Coord{c.X, c.Y + 1}
	case Left:
		return Coord{c.X - 1, c.Y}
	default:
		panic("unknown direction type")
	}
}
