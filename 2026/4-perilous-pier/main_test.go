package main

import (
	_ "embed"
	"strings"
	"testing"
)

// example trims the leading newline and the indentation of a raw string literal.
func example(s string) string {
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
			name: "example 1",
			input: example(`rgbrgbrgbr
							?rv
							o??v???y
							??bg?v??
							??b?????
							???`),
			want: 16,
		},
		{
			name:  "actual",
			input: input,
			want:  7979,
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
			name: "example 1",
			input: example(`rro??
							?g
							?g???
							??r?????
							??g?
							??
							yy?v?o
							???v
							b?g??
							?y??v?or
							????r?o
							??
							?????
							?r??v?r`),
			want: 16,
		},
		{
			name:  "actual",
			input: input,
			want:  1724,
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

func Test_matchesBarcode(t *testing.T) {
	tests := []struct {
		name              string
		barcode           string
		instruction       string
		instructionLength int
		want              bool
	}{
		// The barcode is as long as the instruction.
		{name: "same length, match", barcode: "rgb", instruction: "rgb", instructionLength: 3, want: true},
		{name: "same length, no match", barcode: "rgb", instruction: "rgv", instructionLength: 3, want: false},
		{name: "same length, ? matches any color", barcode: "r?b", instruction: "rvb", instructionLength: 3, want: true},
		{name: "only ?", barcode: "???", instruction: "r", instructionLength: 1, want: true},

		// The barcode is longer than the instruction, so the instruction repeats.
		{name: "repeat 1 color", barcode: "rr", instruction: "r", instructionLength: 1, want: true},
		{name: "repeat 1 color, no match", barcode: "rg", instruction: "r", instructionLength: 1, want: false},
		{name: "puzzle: rgbrgbrgbr", barcode: "rgbrgbrgbr", instruction: "rgb", instructionLength: 3, want: true},
		{name: "puzzle: rgbrgbrgbr, too short", barcode: "rgbrgbrgbr", instruction: "rg", instructionLength: 2, want: false},
		{name: "puzzle: ?rv", barcode: "?rv", instruction: "vr", instructionLength: 2, want: true},
		{name: "puzzle: ?rv, wrong order", barcode: "?rv", instruction: "rv", instructionLength: 2, want: false},
		{name: "puzzle: o??v???y", barcode: "o??v???y", instruction: "ovyvo", instructionLength: 5, want: true},
		{name: "puzzle: ??bg?v??", barcode: "??bg?v??", instruction: "bvbg", instructionLength: 4, want: true},
		{name: "puzzle: ??b?????", barcode: "??b?????", instruction: "b", instructionLength: 1, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("matchesBarcode(%q, %q, %d) panics: %v", tt.barcode, tt.instruction, tt.instructionLength, r)
				}
			}()

			if got := matchesBarcode(tt.barcode, tt.instruction, tt.instructionLength); got != tt.want {
				t.Errorf("matchesBarcode(%q, %q, %d) = %v, want %v", tt.barcode, tt.instruction, tt.instructionLength, got, tt.want)
			}
		})
	}
}
