package main

import (
	"strings"
	"testing"
)

// grid trims the leading newline and the indentation of a raw string literal.
func grid(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSpace(line)
	}
	return strings.Join(lines, "\n")
}

func Test_part1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name: "one square: large corners",
			input: grid(`
				#...#
				.....
				.....
				.....
				#...#`),
			want: 1,
		},
		{
			name: "one square: offset",
			input: grid(`
				.#..#
				.....
				.....
				.#..#
				.....`),
			want: 1,
		},
		{
			name: "one square: 2x2 block",
			input: grid(`
				.....
				.....
				.##..
				.##..
				.....`),
			want: 1,
		},
		{
			name: "one square: noisy",
			input: grid(`
				#.###
				.##.#
				##.##
				.#.#.
				.##.#`),
			want: 1,
		},
		{
			name: "two squares: nested",
			input: grid(`
				#..#
				.##.
				.##.
				#..#`),
			want: 2,
		},
		{
			name: "two squares: shared corner",
			input: grid(`
				#...#
				.....
				..#.#
				.....
				#.#.#`),
			want: 2,
		},
		{
			name: "two squares: 7x7",
			input: grid(`
				#...#..
				.......
				..#...#
				.......
				#...#..
				.......
				..#...#`),
			want: 2,
		},
		{
			name: "two squares: touching blocks",
			input: grid(`
				.##..
				.##.#
				.....
				#.##.
				..##.`),
			want: 2,
		},
		{
			name: "five squares: four small and one large",
			input: grid(`
				#.#.#
				.....
				#.#.#
				.....
				#.#.#`),
			want: 5,
		},
		{
			name: "thirty squares: full 5x5",
			input: grid(`
				#####
				#####
				#####
				#####
				#####`),
			want: 30,
		},
		{
			name:  "actual",
			input: input,
			want:  352,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part1(tt.input); got != tt.want {
				t.Errorf("part1() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_part2(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name: "one square: large corners",
			input: grid(`
				#...#
				.....
				.....
				.....
				#...#`),
			want: 1,
		},
		{
			name: "one square: rotated 5x5",
			input: grid(`
				.#...
				....#
				.....
				#....
				...#.`),
			want: 1,
		},
		{
			name: "one square: diamond",
			input: grid(`
				..#..
				.....
				#...#
				.....
				..#..`),
			want: 1,
		},
		{
			name: "one square: rotated 7x7",
			input: grid(`
				....#..
				.......
				#......
				.......
				......#
				.......
				..#....`),
			want: 1,
		},
		{
			name: "six squares: 3x3 lattice",
			input: grid(`
				#..#..#
				.......
				.......
				#..#..#
				.......
				.......
				#..#..#`),
			want: 6,
		},
		{
			name: "six squares: rotated lattice",
			input: grid(`
				..#....
				....#..
				.#....#
				...#...
				#....#.
				..#....
				....#..`),
			want: 6,
		},
		{
			name: "five squares: noisy",
			input: grid(`
				#.###
				.##.#
				##.##
				.#.#.
				.##.#`),
			want: 5,
		},
		{
			name: "196 squares: full 7x7",
			input: grid(`
				#######
				#######
				#######
				#######
				#######
				#######
				#######`),
			want: 196,
		},
		{
			name:  "actual",
			input: input,
			want:  1794,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part2(tt.input); got != tt.want {
				t.Errorf("part2() = %v, want %v", got, tt.want)
			}
		})
	}
}
