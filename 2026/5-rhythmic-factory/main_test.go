package main

import (
	"testing"
)

func Test_part1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name:  "example 1",
			input: "[9] [*9] [/2] [1->9] [oct] [bksp]",
			want:  4268,
		},
		{
			name:  "actual",
			input: input,
			want:  23444,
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
			name:  "example 1",
			input: "[9] [*9] [/2] [1->9] [oct] [bksp]",
			want:  35332647,
		},
		{
			name:  "actual",
			input: input,
			want:  40914088,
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

func Test_pressButton(t *testing.T) {
	tests := []struct {
		name   string
		screen string
		button button
		want   string
	}{
		// [A]
		{name: "append to 0 replaces it", screen: "0", button: button{typ: TypeAppend, a: 3}, want: "3"},
		{name: "append", screen: "3", button: button{typ: TypeAppend, a: 3}, want: "33"},
		{name: "append 0 to 0", screen: "0", button: button{typ: TypeAppend, a: 0}, want: "0"},
		{name: "append a number with more digits", screen: "12", button: button{typ: TypeAppend, a: 345}, want: "12345"},

		// [*A]
		{name: "mul 0", screen: "0", button: button{typ: TypeMul, a: 11}, want: "0"},
		{name: "mul", screen: "123", button: button{typ: TypeMul, a: 11}, want: "1353"},

		// [/A]
		{name: "div rounds down", screen: "118", button: button{typ: TypeDiv, a: 7}, want: "16"},
		{name: "div again", screen: "16", button: button{typ: TypeDiv, a: 7}, want: "2"},
		{name: "div to 0", screen: "1", button: button{typ: TypeDiv, a: 2}, want: "0"},

		// [A->B]
		{name: "replace all", screen: "101", button: button{typ: TypeReplace, a: 1, b: 8}, want: "808"},
		{name: "replace 0", screen: "0", button: button{typ: TypeReplace, a: 0, b: 8}, want: "8"},
		{name: "replace, no match", screen: "123", button: button{typ: TypeReplace, a: 9, b: 1}, want: "123"},

		// [oct]
		{name: "oct", screen: "123", button: button{typ: TypeOct}, want: "173"},
		{name: "oct again", screen: "173", button: button{typ: TypeOct}, want: "255"},
		{name: "oct 0", screen: "0", button: button{typ: TypeOct}, want: "0"},
		{name: "oct 8", screen: "8", button: button{typ: TypeOct}, want: "10"},

		// [bksp]
		{name: "bksp", screen: "26", button: button{typ: TypeBksp}, want: "2"},
		{name: "bksp the last digit", screen: "2", button: button{typ: TypeBksp}, want: "0"},
		{name: "bksp 0", screen: "0", button: button{typ: TypeBksp}, want: "0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("pressButton(%q, %v) panics: %v", tt.screen, tt.button, r)
				}
			}()

			if got := pressButton(tt.screen, tt.button); got != tt.want {
				t.Errorf("pressButton(%q, %v) = %q, want %q", tt.screen, tt.button, got, tt.want)
			}
		})
	}
}
