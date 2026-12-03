package aoc

import (
	"reflect"
	"slices"
	"testing"
)

func TestCharGrid2D_All(t *testing.T) {
	grid := NewCharGrid2D("ab\ncd")

	var coords []Coord
	var values []byte
	for c, v := range grid.All() {
		coords = append(coords, c)
		values = append(values, v)
	}

	wantCoords := []Coord{{0, 0}, {1, 0}, {0, 1}, {1, 1}}
	if !reflect.DeepEqual(coords, wantCoords) {
		t.Errorf("All() coords = %v, want %v", coords, wantCoords)
	}
	if string(values) != "abcd" {
		t.Errorf("All() values = %q, want %q", values, "abcd")
	}
}

func TestCharGrid2D_All_break(t *testing.T) {
	grid := NewCharGrid2D("ab\ncd")

	count := 0
	for range grid.All() {
		count++
		if count == 3 {
			break
		}
	}
	if count != 3 {
		t.Errorf("count = %d, want 3", count)
	}
}

func TestCharGrid2D_FindAll(t *testing.T) {
	grid := NewCharGrid2D("#..\n.#.\n..#")

	got := slices.Collect(grid.FindAll('#'))
	want := []Coord{{0, 0}, {1, 1}, {2, 2}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("FindAll('#') = %v, want %v", got, want)
	}

	if got := slices.Collect(grid.FindAll('x')); len(got) != 0 {
		t.Errorf("FindAll('x') = %v, want empty", got)
	}
}
