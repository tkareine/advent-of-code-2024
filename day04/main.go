package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"runtime"
	"strings"
	"unicode/utf8"
)

type WordGrid struct {
	lines [][]byte
}

func parseWordGrid(reader io.Reader) (*WordGrid, error) {
	var lines [][]byte

	scanner := bufio.NewScanner(reader)
	lineIdx := 0
	firstLineLen := 0

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		lineLen := len(line)

		if lineIdx == 0 {
			firstLineLen = lineLen
		} else if lineLen != firstLineLen {
			return nil, fmt.Errorf("at line %d: line length should be %d, not %d", lineIdx+1, firstLineLen, lineLen)
		}

		for colIdx, c := range line {
			if c >= utf8.RuneSelf {
				return nil, fmt.Errorf("at line %d, col %d: non-ASCII char %v", lineIdx+1, colIdx+1, c)
			}
		}

		parsedLine := make([]byte, lineLen)
		copy(parsedLine, line)
		lines = append(lines, parsedLine)

		lineIdx += 1
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read failure: %v", err)
	}

	return &WordGrid{lines}, nil
}

type Word []byte

type WordDirection int

const (
	WordDirectionLeftRight = iota + 1
	WordDirectionRightLeft
	WordDirectionTopDown
	WordDirectionDownTop
	WordDirectionTopLeftDownRight
	WordDirectionDownRightTopLeft
	WordDirectionDownLeftTopRight
	WordDirectionTopRightDownLeft
)

func (grid *WordGrid) countWordOccurrences(word Word) int {
	wds := []WordDirection{
		WordDirectionLeftRight,
		WordDirectionRightLeft,
		WordDirectionTopDown,
		WordDirectionDownTop,
		WordDirectionTopLeftDownRight,
		WordDirectionDownRightTopLeft,
		WordDirectionDownLeftTopRight,
		WordDirectionTopRightDownLeft,
	}

	counts := make(chan int, len(wds))
	maxParallelism := runtime.GOMAXPROCS(0)
	semaphore := make(chan byte, maxParallelism)

	log.Printf("Max parallelism %d", maxParallelism)

	for _, direction := range wds {
		semaphore <- 1
		log.Printf("Start count for direction %v", direction)
		go func() {
			counts <- grid.countWordOccurencesInDirection(word, direction)
			log.Printf("Complete count for direction %v", direction)
			<-semaphore
		}()
	}

	var sum int
	for range len(wds) {
		sum += <-counts
	}
	return sum
}

func (grid *WordGrid) byteAt(point Point) *byte {
	if point.x < 0 || point.y < 0 || point.y >= len(grid.lines) {
		return nil
	}

	line := grid.lines[point.y]

	if point.x >= len(line) {
		return nil
	}

	return &line[point.x]
}

func (grid *WordGrid) matchesWordAt(word Word, point Point, direction WordDirection) bool {
	for _, w := range word {
		pc := grid.byteAt(point)
		if pc == nil || *pc != w {
			return false
		}
		point = point.nextPoint(direction)
	}
	return true
}

type Point struct{ x, y int }

func (point Point) nextPoint(direction WordDirection) Point {
	var dx, dy int
	switch direction {
	case WordDirectionLeftRight:
		dx, dy = 1, 0
	case WordDirectionRightLeft:
		dx, dy = -1, 0
	case WordDirectionTopDown:
		dx, dy = 0, 1
	case WordDirectionDownTop:
		dx, dy = 0, -1
	case WordDirectionTopLeftDownRight:
		dx, dy = 1, 1
	case WordDirectionDownRightTopLeft:
		dx, dy = -1, -1
	case WordDirectionDownLeftTopRight:
		dx, dy = 1, -1
	case WordDirectionTopRightDownLeft:
		dx, dy = -1, 1
	}
	return Point{x: point.x + dx, y: point.y + dy}
}

func (grid *WordGrid) countWordOccurencesInDirection(word Word, direction WordDirection) int {
	count := 0

	for x := 0; x < len(grid.lines); x += 1 {
		for y := 0; y < len(grid.lines[x]); y += 1 {
			if grid.matchesWordAt(word, Point{x, y}, direction) {
				count += 1
			}
		}
	}

	return count
}

func main() {
	log.SetPrefix("day04: ")
	log.SetFlags(0)

	if len(os.Args) < 2 {
		log.Fatal("Usage: day04 <input-file>")
	}

	path := os.Args[1]

	file, err := os.Open(path)
	if err != nil {
		log.Fatalf("Failed to open file: %v", err)
	}
	defer file.Close()

	wordGrid, err := parseWordGrid(file)
	if err != nil {
		log.Fatalf("Failed to parse %s: %v", path, err)
	}

	fmt.Printf("Part 1: count XMAS: %d\n", wordGrid.countWordOccurrences(Word("XMAS")))
}
