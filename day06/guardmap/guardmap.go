package guardmap

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/tkareine/advent-of-code-2024/support"
)

type position struct {
	point     point
	direction direction
}

func (pos position) nextGuardPosition(tiles mapTiles) *position {
	nextPoint := pos.point.nextPoint(pos.direction)
	switch tiles.tileAt(nextPoint) {
	case tileEmpty:
		return &position{point: nextPoint, direction: pos.direction}
	case tileObstacle:
		return &position{point: pos.point, direction: pos.direction.turnRight()}
	default:
		return nil
	}
}

type mapTiles [][]tile

func (tiles mapTiles) tileAt(p point) tile {
	if p.y < 0 || p.y >= len(tiles) {
		return tileNone
	}
	row := tiles[p.y]
	if p.x < 0 || p.x >= len(row) {
		return tileNone
	}
	return row[p.x]
}

func (tiles mapTiles) withReplacedTile(p point, t tile) mapTiles {
	newTiles := make(mapTiles, len(tiles))
	for rowIdx, row := range tiles {
		if p.y == rowIdx {
			row = slices.Clone(row)
			row[p.x] = t
		}
		newTiles[rowIdx] = row
	}
	return newTiles
}

type GuardMap struct {
	tiles         mapTiles
	guardPosition position
}

func (gm *GuardMap) NumTiles() int {
	return len(gm.tiles) * len(gm.tiles[0])
}

func ParseMap(reader io.Reader) (*GuardMap, error) {
	tiles := make(mapTiles, 0)

	scanner := bufio.NewScanner(reader)
	rowIdx := 0
	rowSize := -1
	lineNum := 0
	var guardPosition *position

	for scanner.Scan() {
		lineNum += 1

		line := strings.TrimSpace(scanner.Text())

		if len(line) == 0 {
			continue
		} else if rowSize == -1 {
			rowSize = len(line)
		} else if len(line) != rowSize {
			return nil, fmt.Errorf("at line %d: expecting row length %d, not %d", lineNum, rowSize, len(line))
		}

		rowTiles := make([]tile, rowSize)

		for colIdx, ch := range line {
			tile, guardDirection := parseMapElement(ch)
			if tile == tileNone {
				return nil, fmt.Errorf("at line %d, column %d: unexpected character %q", lineNum, colIdx+1, ch)
			}
			rowTiles[colIdx] = tile
			if guardDirection != directionNone {
				if guardPosition != nil {
					return nil, fmt.Errorf("at line %d, column %d: guard positioned another time; it's positioned at (%s) already", lineNum, colIdx+1, guardPosition.point.String())
				}
				guardPosition = &position{point: point{x: colIdx, y: rowIdx}, direction: guardDirection}
			}
		}

		tiles = append(tiles, rowTiles)

		rowIdx += 1
	}

	if len(tiles) == 0 {
		return nil, errors.New("empty input")
	}

	if guardPosition == nil {
		return nil, errors.New("no guard position found")
	}

	return &GuardMap{tiles: tiles, guardPosition: *guardPosition}, nil
}

func parseMapElement(ch int32) (tile, direction) {
	switch ch {
	case '.':
		return tileEmpty, directionNone
	case '#':
		return tileObstacle, directionNone
	case '^':
		return tileEmpty, directionUp
	default:
		return tileNone, directionNone
	}
}

func (gm *GuardMap) NumDistinctGuardVisitedPoints() int {
	visitedTiles := make(map[point]bool)

	pos := gm.guardPosition
	visitedTiles[pos.point] = true

	for {
		nextPos := pos.nextGuardPosition(gm.tiles)

		if nextPos == nil {
			break
		}

		if nextPos.point != pos.point {
			visitedTiles[nextPos.point] = true
		}

		pos = *nextPos
	}

	return len(visitedTiles)
}

func (gm *GuardMap) DoesGuardLoop() bool {
	visitedTiles := make(map[position]bool)

	pos := gm.guardPosition
	visitedTiles[gm.guardPosition] = true

	for {
		nextPos := pos.nextGuardPosition(gm.tiles)

		if nextPos == nil {
			break
		}

		if _, ok := visitedTiles[*nextPos]; ok {
			return true
		}

		visitedTiles[*nextPos] = true

		pos = *nextPos
	}

	return false
}

func (gm *GuardMap) NumObstructionsToLoopGuard(maxParallelism int) int {
	var result atomic.Uint32
	workQueue := make(chan point, maxParallelism)
	var wg sync.WaitGroup

	worker := func(workId uint, p point) {
		newGm := GuardMap{
			tiles:         gm.tiles.withReplacedTile(p, tileObstacle),
			guardPosition: gm.guardPosition,
		}
		if newGm.DoesGuardLoop() {
			result.Add(1)
		}
	}

	wg.Go(func() {
		support.Parallelize(maxParallelism, workQueue, worker)
	})

	wg.Go(func() {
		for rowIdx, row := range gm.tiles {
			for colIdx, _ := range row {
				p := point{x: colIdx, y: rowIdx}
				if p != gm.guardPosition.point && gm.tiles.tileAt(p) == tileEmpty {
					workQueue <- point{x: colIdx, y: rowIdx}
				}
			}
		}
		close(workQueue)
	})

	wg.Wait()

	return int(result.Load())
}
