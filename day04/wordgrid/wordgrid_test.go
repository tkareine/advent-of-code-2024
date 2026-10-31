package wordgrid

import (
	"reflect"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	t.Run("4x3", func(t *testing.T) {
		actual, err := Parse(strings.NewReader(`ABCD
EFGH

IJKL`))
		if err != nil {
			t.Errorf("Parse() err = %v", err)
			return
		}
		expectedLines := [][]byte{
			{'A', 'B', 'C', 'D'},
			{'E', 'F', 'G', 'H'},
			{'I', 'J', 'K', 'L'},
		}
		if !reflect.DeepEqual(actual.lines, expectedLines) {
			t.Errorf("Parse() actual.lines = %v, expectedLines = %v", actual, expectedLines)
		}
	})

	tests := []struct {
		name          string
		grid          string
		expectedError string
	}{
		{name: "empty", grid: "", expectedError: "empty input"},
		{name: "line 2 too short", grid: "ABCD\nEFG\n", expectedError: "at line 2: line length should be 4, not 3"},
		{name: "line 2 too long", grid: "ABC\nEFGH\n", expectedError: "at line 2: line length should be 3, not 4"},
		{name: "line 1 col 3 digit", grid: "AB3\n", expectedError: "at line 1, col 3: non-ASCII letter 51"},
		{name: "line 1 col 3 ⚠️", grid: "AB⚠️\n", expectedError: "at line 1, col 3: non-ASCII letter 9888"},
		{name: "line 2 col 3 digit when empty line before", grid: "\nBB3\n", expectedError: "at line 2, col 3: non-ASCII letter 51"},
		{name: "line 3 col 3 digit when empty line between", grid: "AAA\n\nBB3\n", expectedError: "at line 3, col 3: non-ASCII letter 51"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			grid, err := Parse(strings.NewReader(tt.grid))
			if err == nil {
				t.Errorf("Parse() grid = %v, err = %v", grid, err)
				return
			}
			actualError := err.Error()
			if actualError != tt.expectedError {
				t.Errorf(`Parse() actualError = "%s" expectedError = "%s"`, actualError, tt.expectedError)
			}
		})
	}
}

func TestWordGrid_CountWordsInDirection(t *testing.T) {
	tests := []struct {
		name          string
		grid          string
		direction     WordDirection
		expectedCount int
	}{
		{name: "0 for left to right", grid: "OOO", direction: WordDirectionLeftRight, expectedCount: 0},
		{name: "1 for left to right", grid: "OMASO", direction: WordDirectionLeftRight, expectedCount: 1},
		{name: "0 for right to left", grid: "OMASO", direction: WordDirectionRightLeft, expectedCount: 0},
		{name: "0 for right to left", grid: "OSAMO", direction: WordDirectionRightLeft, expectedCount: 1},
		{name: "1 for top to down", grid: `
OOO
OMO
OAO
OSO
`, direction: WordDirectionTopDown, expectedCount: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			grid, err := Parse(strings.NewReader(tt.grid))
			if err != nil {
				t.Errorf("Parse() grid = %v, err = %v", grid, err)
				return
			}
			if actualCount := grid.CountWordsInDirection(Word("MAS"), tt.direction); actualCount != tt.expectedCount {
				t.Errorf("CountWordsInDirection() = %v, expectedCount = %v", actualCount, tt.expectedCount)
			}
		})
	}
}

func TestWordGrid_CountWords(t *testing.T) {
	tests := []struct {
		name          string
		grid          string
		expectedCount int
	}{
		{name: "not found", grid: "OOO\n", expectedCount: 0},
		{name: "9 for words centered on the first character", grid: `
SOSOS
OAAAO
SAMAS
OAAAO
SOSOS
`, expectedCount: 8},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			grid, err := Parse(strings.NewReader(tt.grid))
			if err != nil {
				t.Errorf("Parse() grid = %v, err = %v", grid, err)
				return
			}
			if actualCount := grid.CountWords(Word("MAS"), 1); actualCount != tt.expectedCount {
				t.Errorf("CountWords() = %v, expectedCount = %v", actualCount, tt.expectedCount)
			}
		})
	}
}

func TestWordGrid_CountCrossedWords(t *testing.T) {
	tests := []struct {
		name          string
		grid          string
		expectedCount int
	}{
		{name: "not found", grid: "OOO", expectedCount: 0},
		{name: "1 crossed words", grid: `
MOM
OAA
SAS
`, expectedCount: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			grid, err := Parse(strings.NewReader(tt.grid))
			if err != nil {
				t.Errorf("Parse() grid = %v, err = %v", grid, err)
				return
			}
			if actualCount := grid.CountCrossedWords(Word("MAS")); actualCount != tt.expectedCount {
				t.Errorf("CountCrossedWords() = %v, expectedCount = %v", actualCount, tt.expectedCount)
			}
		})
	}
}
