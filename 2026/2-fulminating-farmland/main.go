package main

import (
	_ "embed"
	"flag"
	"fmt"
	"slices"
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
	instructions := []rune(input)

	currPos := findPos('r')
	for _, v := range instructions {
		reqPos := findPos(v)
		ans += calcDist(currPos, reqPos)
		currPos = reqPos
	}

	return ans
}

func part2(input string) (ans int) {
	instructions := []rune(input)

	mapLettersToCount := map[rune]int{}
	for _, v := range instructions {
		mapLettersToCount[v]++
	}

	hasAnyLetters := func() bool {
		for _, v := range mapLettersToCount {
			if v > 0 {
				return true
			}
		}
		return false
	}

	prevLetter := func(from rune) rune {
		if from == rainbow[0] {
			return rainbow[len(rainbow)-1]
		} else {
			return rainbow[findPos(from)-1]
		}
	}

	findNextBestLetter := func(from rune) rune {
		if mapLettersToCount[from] > 0 {
			return from
		}

		testLetter := from
		for i := 0; i < len(rainbow); i++ {
			testLetter = prevLetter(testLetter)
			if mapLettersToCount[testLetter] > 0 {
				return testLetter
			}
		}

		panic("no more letters left")
	}

	currLetter := 'r'
	currPos := 0
	for hasAnyLetters() {
		nextLetter := findNextBestLetter(currLetter)
		nextPos := findPos(nextLetter)

		ans += calcDist(currPos, nextPos)
		mapLettersToCount[nextLetter]--

		currLetter, currPos = nextLetter, nextPos
	}

	return ans
}

var rainbow = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

func findPos(color rune) int {
	return slices.Index(rainbow, color)
}

func calcDist(from, to int) int {
	if to > from {
		return to - from
	} else {
		return len(rainbow) + to - from
	}
}
