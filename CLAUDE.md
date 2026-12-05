# Advent of Code (Go)

## Puzzles are for the user to solve

The user solves the puzzles. Do not solve a puzzle, write solution code, or give hints or tips unless the user asks for it explicitly.

## Repository layout

- `<year>/<day>-<slug>/` holds one puzzle: `main.go`, `main_test.go`, `input.txt`. Example: `2026/4-perilous-pier`.
- `<year>/next/` is the template for a new day.
- `aoc/` is a shared package (`ParseLines`, `ParseNumbers`, grids, coords, clipboard).
- `input.txt` is git-ignored. Do not commit it.
- Do not use `make skeleton`, `make input` or `make prompt`. The `cmd/` scripts depend on an external package that this repo does not have.

## Set up a new day

If the user does not give a day, use today's puzzle (today's date, current year).

1. Read the puzzle. Load the cookie from `.env` (`AOC_SESSION_COOKIE`) and fetch the page into the scratchpad:
   ```sh
   source .env
   curl -s -A "github.com/otsec/advent-of-code" -b "session=$AOC_SESSION_COOKIE" \
     https://adventofcode.com/<year>/day/<day> -o puzzle.html
   ```
   Extract the text of each `<article>` and each `<pre><code>` block. Do not print the cookie.
2. Copy the template directory (not `cmd/`):
   ```sh
   cp -R <year>/next <year>/<day>-<slug>
   ```
   Make the slug from the puzzle title in kebab case. Example: "Day 5: Rhythmic Factory" gives `5-rhythmic-factory`.
3. Remove `input_test.txt` from the new directory. The tests use the `example` func instead.
4. Fetch the input into `<year>/<day>-<slug>/input.txt`:
   ```sh
   curl -s -A "github.com/otsec/advent-of-code" -b "session=$AOC_SESSION_COOKIE" \
     https://adventofcode.com/<year>/day/<day>/input -o <year>/<day>-<slug>/input.txt
   ```
5. Put the examples into `main_test.go` with the `example` func (see `2026/4-perilous-pier/main_test.go`):
   ```go
   // example trims the leading newline and the indentation of a raw string literal.
   func example(s string) string {
   	lines := strings.Split(strings.TrimSpace(s), "\n")
   	for i, line := range lines {
   		lines[i] = strings.TrimSpace(line)
   	}
   	return strings.Join(lines, "\n")
   }
   ```
   - Put each example in a raw string literal: `input: example(\`...\`)`.
   - Set `want` to the answer from the puzzle text.
   - Keep the `actual` test cases commented out until the user knows the answer.
   - For part 2, keep `want: 0` until part 2 is open. Then fetch the page again and add the part 2 examples.
6. Run `go vet` and `go test` in the new directory. The tests must compile. The example tests fail until the user writes the solution.
7. Do not show the solution or hints. Give the user only the puzzle title and the new directory.

## Run

```sh
go test ./2026/5-rhythmic-factory/
go run ./2026/5-rhythmic-factory/ -part 2
```
