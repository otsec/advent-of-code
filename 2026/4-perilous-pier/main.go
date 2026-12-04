package main

import (
	_ "embed"
	"flag"
	"fmt"
	"strings"

	"github.com/emirpasic/gods/queues/priorityqueue"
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
	for _, line := range aoc.ParseLines(input) {
		ans += processBarcode(line)
	}

	return ans
}

func part2(input string) (ans int) {
	oneLongBarcode := strings.ReplaceAll(input, "\n", "")
	ans = processBarcode(oneLongBarcode)
	return ans
}

type queueItem struct {
	value    string
	priority int
	seq      int
}

func processBarcode(line string) int {
	colors := "roygbv"

	q := priorityqueue.NewWith(func(a, b interface{}) int {
		x, y := a.(queueItem), b.(queueItem)
		if x.priority != y.priority {
			return x.priority - y.priority // lower priority first
		}
		return y.seq - x.seq // equal priority: last pushed first (LIFO)
	})

	seq := 0
	push := func(value string, priority int) {
		q.Enqueue(queueItem{value, priority, seq})
		seq++
	}

	for _, c := range colors {
		push(string(c), 1)
	}

	for !q.Empty() {
		item, _ := q.Dequeue()
		v := item.(queueItem).value

		if isSolution(line, v) {
			return len(v)
		}

		if len(v) == len(line) {
			continue
		}

		prefixPotential := lengthToMatchBarcode(line, v)
		if prefixPotential == -1 {
			continue
		}

		for _, c := range colors {
			push(v+string(c), prefixPotential)
		}
	}

	panic("solution not found")
}

func lengthToMatchBarcode(barcode, prefix string) int {
	for l := len(prefix); l <= len(barcode); l++ {
		if matchesBarcode(barcode, prefix, l) {
			return l
		}
	}
	return -1
}

func isSolution(barcode string, instruction string) bool {
	for i := 0; i < len(barcode); i++ {
		if barcode[i] == '?' {
			continue
		}

		j := i % len(instruction)
		if barcode[i] != instruction[j] {
			return false
		}
	}

	return true
}

func matchesBarcode(barcode string, instruction string, instructionLength int) bool {
	if instructionLength < len(instruction) {
		panic(fmt.Sprintf("instructionLength %v < len of instruction %v", instructionLength, instruction))
	}

	for i := 0; i < len(instruction); i++ {
		for j := i % instructionLength; j < len(barcode); j += instructionLength {
			if barcode[j] == '?' {
				continue
			}
			if barcode[j] != instruction[i] {
				return false
			}
		}
	}

	return true
}
