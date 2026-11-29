package guardmap

import (
	"reflect"
	"strings"
	"testing"
)

const exampleGuardMap = `
....#.....
.........#
..........
..#.......
.......#..
..........
.#..^.....
........#.
#.........
......#...
`

func TestParseMap(t *testing.T) {
	t.Run("6x4", func(t *testing.T) {
		actual, err := ParseMap(strings.NewReader(`
...#..
......
...^.#
.#....
`))
		if err != nil {
			t.Errorf("ParseMap() err = %v", err)
			return
		}

		if actual.guardPosition.point != (point{x: 3, y: 2}) {
			t.Errorf("ParseMap() actual.guardPosition.point = %v", actual.guardPosition.point)
			return
		}

		if actual.guardPosition.direction != directionUp {
			t.Errorf("ParseMap() actual.guardPosition.direction = %v", actual.guardPosition.direction)
			return
		}

		if reflect.DeepEqual(actual.tiles, mapTiles{
			{1, 1, 1, 1, 2, 1, 1},
			{1, 1, 1, 1, 1, 1, 1},
			{1, 1, 1, 1, 1, 1, 2},
			{1, 2, 1, 1, 1, 1, 1},
		}) {
			t.Errorf("ParseMap() actual.tiles = %v", actual.tiles)
			return
		}
	})

	tests := []struct {
		name          string
		guardmap      string
		expectedError string
	}{
		{name: "empty", guardmap: "", expectedError: "empty input"},
		{name: "no guard position", guardmap: ".", expectedError: "no guard position found"},
		{name: "line 2 too long", guardmap: "..\n...", expectedError: "at line 2: expecting row length 2, not 3"},
		{name: "line 2 too short", guardmap: "..\n.", expectedError: "at line 2: expecting row length 2, not 1"},
		{name: "unexpected character", guardmap: ",", expectedError: "at line 1, column 1: unexpected character ','"},
		{name: "guard positioned twice", guardmap: "..^\n.^.", expectedError: "at line 2, column 2: guard positioned another time; it's positioned at (2, 0) already"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			guardMap, err := ParseMap(strings.NewReader(tt.guardmap))
			if err == nil {
				t.Errorf("ParseMap() guardmap = %v", guardMap)
				return
			}
			actualError := err.Error()
			if actualError != tt.expectedError {
				t.Errorf(`ParseMap() actualError = "%s" expectedError = "%s"`, actualError, tt.expectedError)
				return
			}
		})
	}
}

func TestGuardMap_NumDistinctGuardVisitedPoints(t *testing.T) {
	guardMap, err := ParseMap(strings.NewReader(exampleGuardMap))

	if err != nil {
		t.Errorf("ParseMap() err = %v", err)
		return
	}

	if numVisitedPoints := guardMap.NumDistinctGuardVisitedPoints(); numVisitedPoints != 41 {
		t.Errorf("NumDistinctGuardVisitedPoints() = %d, expecting 41", numVisitedPoints)
		return
	}
}

func TestGuardMap_NumObstructionsToLoopGuard(t *testing.T) {
	guardMap, err := ParseMap(strings.NewReader(exampleGuardMap))

	if err != nil {
		t.Errorf("ParseMap() err = %v", err)
		return
	}

	if numLoopObstructions := guardMap.NumObstructionsToLoopGuard(1); numLoopObstructions != 6 {
		t.Errorf("NumObstructionsToLoopGuard() = %d, expecting 6", numLoopObstructions)
		return
	}
}
