package wordgrid

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"strings"
	"sync/atomic"
	"unicode"
	"unicode/utf8"

	"github.com/tkareine/advent-of-code-2024/support"
)

type WordGrid struct {
	lines [][]byte
}

func Parse(reader io.Reader) (*WordGrid, error) {
	var lines [][]byte

	scanner := bufio.NewScanner(reader)
	lineNum := 0
	firstLineLen := 0

	for scanner.Scan() {
		lineNum += 1

		line := strings.TrimSpace(scanner.Text())
		lineLen := len(line)

		if lineLen == 0 {
			continue
		}

		if len(lines) == 0 {
			firstLineLen = lineLen
		} else if lineLen != firstLineLen {
			return nil, fmt.Errorf("at line %d: line length should be %d, not %d", lineNum, firstLineLen, lineLen)
		}

		for colIdx, c := range line {
			if !unicode.IsLetter(c) || c >= utf8.RuneSelf {
				return nil, fmt.Errorf("at line %d, col %d: non-ASCII letter %v", lineNum, colIdx+1, c)
			}
		}

		parsedLine := make([]byte, lineLen)
		copy(parsedLine, line)
		lines = append(lines, parsedLine)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read failure: %v", err)
	}

	if len(lines) == 0 {
		return nil, fmt.Errorf("empty input")
	}

	return &WordGrid{lines}, nil
}

func (grid *WordGrid) CountWords(word Word, maxParallelism int) int {
	if len(word) == 0 {
		log.Fatalf("word length must be positive, was 0")
	}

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

	var countSum atomic.Uint32
	workQueue := make(chan WordDirection, len(wds))

	for _, direction := range wds {
		workQueue <- direction
	}

	close(workQueue)

	support.Parallelize(maxParallelism, workQueue, func(workId uint, direction WordDirection) {
		count := grid.CountWordsInDirection(word, direction)
		countSum.Add(uint32(count))
	})

	return int(countSum.Load())
}

func (grid *WordGrid) CountWordsInDirection(word Word, direction WordDirection) int {
	count := 0

	for y, line := range grid.lines {
		for x := range line {
			if grid.matchesWordAt(word, point{x, y}, direction) {
				count += 1
			}
		}
	}

	return count
}

func (grid *WordGrid) CountCrossedWords(word Word) int {
	if len(word)%2 == 0 {
		log.Fatalf("word length must be positive and odd, was %d", len(word))
	}

	wordPartLen := len(word) / 2
	middleChar := word[wordPartLen]

	count := 0

	for y, line := range grid.lines {
		for x, c := range line {
			if c == middleChar {
				matchesDiagTopLeftDownRight :=
					grid.matchesWordAt(word, point{x - wordPartLen, y - wordPartLen}, WordDirectionTopLeftDownRight) ||
						grid.matchesWordAt(word, point{x + wordPartLen, y + wordPartLen}, WordDirectionDownRightTopLeft)

				if !matchesDiagTopLeftDownRight {
					continue
				}

				matchesDiagTopRightDownLeft :=
					grid.matchesWordAt(word, point{x + wordPartLen, y - wordPartLen}, WordDirectionTopRightDownLeft) ||
						grid.matchesWordAt(word, point{x - wordPartLen, y + wordPartLen}, WordDirectionDownLeftTopRight)

				if !matchesDiagTopRightDownLeft {
					continue
				}

				count += 1
			}
		}
	}

	return count
}

func (grid *WordGrid) byteAt(point point) *byte {
	if point.x < 0 || point.y < 0 || point.y >= len(grid.lines) {
		return nil
	}

	line := grid.lines[point.y]

	if point.x >= len(line) {
		return nil
	}

	return &line[point.x]
}

func (grid *WordGrid) matchesWordAt(word Word, point point, direction WordDirection) bool {
	for _, w := range word {
		pc := grid.byteAt(point)
		if pc == nil || *pc != w {
			return false
		}
		point = point.nextPoint(direction)
	}
	return true
}
