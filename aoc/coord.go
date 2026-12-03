package aoc

type Coord struct {
	X, Y int
}

func (c Coord) Top() Coord {
	return Coord{c.X, c.Y - 1}
}

func (c Coord) Right() Coord {
	return Coord{c.X + 1, c.Y}
}

func (c Coord) Bottom() Coord {
	return Coord{c.X, c.Y + 1}
}

func (c Coord) Left() Coord {
	return Coord{c.X - 1, c.Y}
}
