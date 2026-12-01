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
	// do this in init (not main) so test file has same input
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
	parsed := aoc.ParseLines(input)
	_ = parsed

	return ans
}

func part2(input string) (ans int) {
	parsed := aoc.ParseLines(input)
	_ = parsed

	return ans
}
