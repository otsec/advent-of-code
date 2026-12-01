package main

import (
	"bytes"
	_ "embed"
	"flag"
	"fmt"
	"math"
	"os/exec"
	"regexp"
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
	points := parseInput(input)

	var maxArea float64
	for i := 0; i < len(points); i++ {
		for j := i + 1; j < len(points); j++ {
			width := math.Abs(float64(points[i].x-points[j].x)) + 1
			height := math.Abs(float64(points[i].y-points[j].y)) + 1
			area := width * height
			if area > maxArea {
				maxArea = area
			}
		}
	}

	return int(maxArea)
}

func part2(input string) (ans int) {
	points := parseInput(input)

	sides := make([]Line, 0, len(points))
	for i := 1; i < len(points); i++ {
		sides = append(sides, Line{points[i-1], points[i]})
	}

	var maxArea float64
	for i := 0; i < len(points); i++ {
		for j := i + 1; j < len(points); j++ {
			p1 := points[i]
			p3 := points[j]
			p2 := Point2D{p3.x, p1.y}
			p4 := Point2D{p1.x, p3.y}

			lines := []Line{
				{p1, p2},
				{p2, p3},
				{p3, p4},
				{p4, p1},
			}

			for _, line := range lines {
				if intersectAny(line, sides) {
					continue
				}
			}

			width := math.Abs(float64(points[i].x-points[j].x)) + 1
			height := math.Abs(float64(points[i].y-points[j].y)) + 1
			area := width * height
			if area > maxArea {
				maxArea = area
			}
		}
	}

	return ans
}

type Point2D struct {
	x, y int
}

type Line struct {
	start, end Point2D
}

func intersectAny(line Line, sides []Line) bool {
	for _, side := range sides {
		if intersect(line, side) {
			return true
		}
	}
	return false
}

func intersect(l1, l2 Line) bool {
	if l1.start.x < l2.end.x && l1.end.x > l2.start.x {
		if l1.start.y < l2.end.y && l1.end.y > l2.start.y {
			return true
		}
	}
	return false
}

func parseInput(input string) []Point2D {
	lines := strings.Split(input, "\n")
	points := make([]Point2D, len(lines))
	for i, line := range lines {
		nums := parseNumbers(line)
		points[i] = Point2D{nums[0], nums[1]}
	}
	return points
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
