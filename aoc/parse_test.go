package aoc

import (
	"slices"
	"testing"
)

func TestParseLines(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{name: "empty", input: "", want: nil},
		{name: "one line", input: "abc", want: []string{"abc"}},
		{name: "final newline", input: "a\nb\n", want: []string{"a", "b"}},
		{name: "empty line in the middle", input: "a\n\nb", want: []string{"a", "", "b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParseLines(tt.input); !slices.Equal(got, tt.want) {
				t.Errorf("ParseLines() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseNumbers(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []int
	}{
		{name: "empty", input: "", want: []int{}},
		{name: "text around numbers", input: "x=12, y=7", want: []int{12, 7}},
		{name: "many lines", input: "1 2\n3\n", want: []int{1, 2, 3}},
		{name: "range", input: "3-5", want: []int{3, 5}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParseNumbers(tt.input); !slices.Equal(got, tt.want) {
				t.Errorf("ParseNumbers() = %v, want %v", got, tt.want)
			}
		})
	}
}
