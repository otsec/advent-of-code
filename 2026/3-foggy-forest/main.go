package main

import (
	_ "embed"
	"flag"
	"fmt"
	"strings"

	"github.com/otsec/advent-of-code/aoc"
)

//go:embed input.txt
var input string

func init() {
	input = strings.TrimRight(input, "\n")
	if len(input) == 0 {
		panic("empty input.txt file")
	}
}

func main() {
	var part int
	flag.IntVar(&part, "part", 1, "part 1 or 2")
	flag.Parse()
	fmt.Println("Running part", part)

	if part == 1 {
		ans := part1(input)
		aoc.CopyToClipboard(fmt.Sprintf("%v", ans))
		fmt.Println("Output:", ans)
	} else {
		ans := part2(input)
		aoc.CopyToClipboard(fmt.Sprintf("%v", ans))
		fmt.Println("Output:", ans)
	}
}

func part1(input string) (ans int) {
	grid := aoc.NewCharGrid2D(input)

	for c1 := range grid.FindAll('#') {
		for x2 := c1.X + 1; x2 < grid.Width(); x2++ {
			c2 := aoc.Coord{x2, c1.Y}
			if grid.At(c2) == '#' && isNormalSquare(grid, c1, c2) {
				ans++
			}
		}
	}

	return ans
}

func part2(input string) (ans int) {
	grid := aoc.NewCharGrid2D(input)

	for c1 := range grid.FindAll('#') {
		for y2 := c1.Y; y2 < grid.Height(); y2++ {
			for x2 := c1.X + 1; x2 < grid.Width(); x2++ {
				c2 := aoc.Coord{x2, y2}
				if grid.At(c2) == '#' && isRotatedSquare(grid, c1, c2) {
					ans++
				}
			}
		}
	}

	return ans
}

func isNormalSquare(grid *aoc.CharGrid2D, c1, c2 aoc.Coord) bool {
	dx := c2.X - c1.X

	c3 := aoc.Coord{c1.X, c1.Y + dx}
	if !grid.Within(c3) || grid.At(c3) != '#' {
		return false
	}

	c4 := aoc.Coord{c3.X + dx, c3.Y}
	if !grid.Within(c4) || grid.At(c4) != '#' {
		return false
	}

	return true
}

func isRotatedSquare(grid *aoc.CharGrid2D, c1, c2 aoc.Coord) bool {
	dx := c2.X - c1.X
	dy := c2.Y - c1.Y

	c3 := aoc.Coord{c1.X - dy, c1.Y + dx}
	if !grid.Within(c3) || grid.At(c3) != '#' {
		return false
	}

	c4 := aoc.Coord{c3.X + dx, c3.Y + dy}
	if !grid.Within(c4) || grid.At(c4) != '#' {
		return false
	}

	return true
}
