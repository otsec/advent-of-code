package main

import (
	_ "embed"
	"flag"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	llq "github.com/emirpasic/gods/queues/linkedlistqueue"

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
	buttons := parseCommands(input)

	vals := map[string]bool{}

	screen1 := "0"
	for i := 0; i < len(buttons); i++ {
		screen2 := pressButton(screen1, buttons[i])
		for j := 0; j < len(buttons); j++ {
			screen3 := pressButton(screen2, buttons[j])
			for k := 0; k < len(buttons); k++ {
				screen4 := pressButton(screen3, buttons[k])
				vals[screen4] = true
			}
		}
	}

	for k, _ := range vals {
		ans += assertInt(k)
	}

	return ans
}

func part2(input string) (ans int) {
	buttons := parseCommands(input)

	q := llq.New()
	visited := map[string]bool{}

	var push = func (screen string) {
		if visited[screen] == false {
			q.Enqueue(screen)
			visited[screen] = true
		}
	}

	var pop = func () string {
		val, _ := q.Dequeue()
		return val.(string)
	}

	push("0")
	for !q.Empty() {
		val := pop()
		for _, bt := range buttons {
			push(pressButtonSafe(val, bt))
		}
	}

	for k, _ := range visited {
		ans += assertInt(k)
	}

	return ans
}

type ButtonType int

const (
	TypeInvalid ButtonType = iota
	TypeAppend             // [A]
	TypeMul                // [*A]
	TypeDiv                // [/A]
	TypeReplace            // [A->B]
	TypeOct                // [oct]
	TypeBksp               // [bksp]
)

func (bt ButtonType) String() string {
	switch bt {
	case TypeAppend:
		return "append"
	case TypeMul:
		return "mul"
	case TypeDiv:
		return "div"
	case TypeReplace:
		return "replace"
	case TypeOct:
		return "oct"
	case TypeBksp:
		return "bksp"
	}
	return fmt.Sprintf("ButtonType(%d)", int(bt))
}

type button struct {
	typ ButtonType
	a   int
	b   int
}

func pressButton(screen string, bt button) string {
	v := assertInt(screen)

	switch bt.typ {
	case TypeAppend:
		if screen == "0" {
			return strconv.Itoa(bt.a)
		} else {
			return screen + strconv.Itoa(bt.a)
		}
	case TypeMul:
		return strconv.Itoa(v * bt.a)
	case TypeDiv:
		return strconv.Itoa(v / bt.a)
	case TypeReplace:
		return strings.ReplaceAll(screen, strconv.Itoa(bt.a), strconv.Itoa(bt.b))
	case TypeOct:
		return strconv.FormatInt(int64(v), 8)
	case TypeBksp:
		if len(screen) == 1 {
			return "0"
		} else {
			return screen[:len(screen)-1]
		}
	default:
		panic(fmt.Sprintf("unknown button type: %v", bt.typ))
	}
}

func pressButtonSafe(prev string, bt button) string {
	next := pressButton(prev, bt)
	if len(next) > 4 {
		return prev
	} else {
		return next
	}
}

var re = regexp.MustCompile(`\[(.*?)\]`)

func parseCommands(input string) []button {
	var parsed []button
	for _, match := range re.FindAllStringSubmatch(input, -1) {
		parsed = append(parsed, parseButton(match[1]))
	}
	return parsed
}

func parseButton(raw string) button {
	if raw == "oct" {
		return button{typ: TypeOct}
	}

	if raw == "bksp" {
		return button{typ: TypeBksp}
	}

	if rest, ok := strings.CutPrefix(raw, "*"); ok {
		return button{typ: TypeMul, a: assertInt(rest)}
	}

	if rest, ok := strings.CutPrefix(raw, "/"); ok {
		return button{typ: TypeDiv, a: assertInt(rest)}
	}

	if a, b, ok := strings.Cut(raw, "->"); ok {
		return button{
			typ: TypeReplace,
			a:   assertInt(a),
			b:   assertInt(b),
		}
	}

	return button{
		typ: TypeAppend,
		a:   assertInt(raw),
	}
}

func assertInt(raw string) int {
	v, err := strconv.Atoi(raw)
	if err != nil {
		panic(fmt.Sprintf("cannot convert int from: %v", raw))
	}
	return v
}
