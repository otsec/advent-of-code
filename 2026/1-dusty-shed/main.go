package main

import (
	"bytes"
	_ "embed"
	"flag"
	"fmt"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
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
		CopyToClipboard(fmt.Sprintf("%v", ans))
		fmt.Println("Output:", ans)
	} else {
		ans := part2(input)
		CopyToClipboard(fmt.Sprintf("%v", ans))
		fmt.Println("Output:", ans)
	}
}

func part1(input string) int {
	parsed := parseNumbers(input)

	mapIdCount := map[int]int{}
	for _, num := range parsed {
		mapIdCount[num]++
	}

	ids := make([]int, 0, len(mapIdCount))
	for k, _ := range mapIdCount {
		ids = append(ids, k)
	}

	slices.SortFunc(ids, func(a, b int) int {
		return mapIdCount[b] - mapIdCount[a]
	})

	return ids[0] * ids[1] * ids[2]
}

func part2(input string) (ans int) {
	parsed := parseNumbers(input)

	mapIdCount := map[int]int{}
	for _, num := range parsed {
		mapIdCount[num]++
	}

	ids := make([]int, 0, len(mapIdCount))
	for k, _ := range mapIdCount {
		ids = append(ids, k)
	}

	slices.SortFunc(ids, func(a, b int) int {
		return mapIdCount[a] - mapIdCount[b]
	})

	return ids[0] * ids[1] * ids[2]
}

func parseNumbers(input string) []int {
	re := regexp.MustCompile(`\d+`)
	matches := re.FindAllString(input, -1)
	nums := make([]int, len(matches))
	for i, match := range matches {
		nums[i], _ = strconv.Atoi(match)
	}
	return nums
}

// CopyToClipboard is for macOS
func CopyToClipboard(text string) error {
	command := exec.Command("pbcopy")
	command.Stdin = bytes.NewReader([]byte(text))

	if err := command.Start(); err != nil {
		return fmt.Errorf("error starting pbcopy command: %w", err)
	}

	err := command.Wait()
	if err != nil {
		return fmt.Errorf("error running pbcopy %w", err)
	}

	return nil
}
