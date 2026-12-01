// Package aoc holds helpers that the daily challenges of all years can share.
package aoc

import (
	"regexp"
	"strconv"
	"strings"
)

var numberRe = regexp.MustCompile(`\d+`)

// ParseLines splits the input into lines. It ignores newlines at the end of
// the input, so an input with a final newline gives no empty last line.
func ParseLines(input string) []string {
	input = strings.TrimRight(input, "\n")
	if input == "" {
		return nil
	}
	return strings.Split(input, "\n")
}

// ParseNumbers returns all unsigned integers in the input, in order.
// It ignores a minus sign, so "3-5" gives [3 5].
func ParseNumbers(input string) []int {
	matches := numberRe.FindAllString(input, -1)
	nums := make([]int, len(matches))
	for i, match := range matches {
		nums[i], _ = strconv.Atoi(match)
	}
	return nums
}
