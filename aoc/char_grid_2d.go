package aoc

import (
	"fmt"
	"iter"
	"strings"
)

type CharGrid2D struct {
	lines []string
}

func NewCharGrid2D(input string) *CharGrid2D {
	lines := strings.Split(input, "\n")
	return &CharGrid2D{lines}
}

func (f *CharGrid2D) Width() int {
	return len(f.lines[0])
}

func (f *CharGrid2D) Height() int {
	return len(f.lines)
}

func (f *CharGrid2D) Within(c Coord) bool {
	if c.Y < 0 || c.Y >= f.Height() {
		return false
	}
	if c.X < 0 || c.X >= f.Width() {
		return false
	}
	return true
}

func (f *CharGrid2D) At(c Coord) byte {
	return f.lines[c.Y][c.X]
}

// All yields each coordinate and its value, row by row from the top left.
func (f *CharGrid2D) All() iter.Seq2[Coord, byte] {
	return func(yield func(Coord, byte) bool) {
		for y, line := range f.lines {
			for x := 0; x < len(line); x++ {
				if !yield(Coord{x, y}, line[x]) {
					return
				}
			}
		}
	}
}

// FindAll yields each coordinate that contains v, in the same order as All.
func (f *CharGrid2D) FindAll(v byte) iter.Seq[Coord] {
	return func(yield func(Coord) bool) {
		for c, at := range f.All() {
			if at == v && !yield(c) {
				return
			}
		}
	}
}

func (f *CharGrid2D) Set(c Coord, v byte) {
	line := []byte(f.lines[c.Y])
	line[c.X] = v
	f.lines[c.Y] = string(line)
}

func (f *CharGrid2D) ToString() string {
	return strings.Join(f.lines, "\n")
}

func (f *CharGrid2D) Print() {
	fmt.Println(f.ToString())
}
