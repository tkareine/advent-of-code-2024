package reports

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type ReportLevels []uint16

type levelOrdering int

const (
	LevelOrderingUnknown levelOrdering = iota
	LevelOrderingIncreasing
	LevelOrderingDecreasing
)

func (levelOrdering levelOrdering) IsSafe(levelDiff int32) bool {
	if levelOrdering == LevelOrderingUnknown {
		panic("precondition failed: levelOrdering must not be LevelOrderingUnknown")
	}
	return (levelOrdering == LevelOrderingIncreasing && levelDiff > 0) || (levelOrdering == LevelOrderingDecreasing && levelDiff < 0)
}

func (reportLevels ReportLevels) IsSafe(dampenedIndex int) bool {
	var prevLevel *uint16

	levelOrdering := LevelOrderingUnknown

	for idx, currLevel := range reportLevels {
		if dampenedIndex >= 0 && idx == dampenedIndex {
			continue // Ignore level at this index
		}

		if prevLevel == nil {
			prevLevel = &currLevel
			continue
		}

		levelDiff := int32(currLevel) - int32(*prevLevel)

		if levelDiff == 0 || levelDiff > 3 || levelDiff < -3 {
			return false
		}

		prevLevel = &currLevel

		if levelOrdering == LevelOrderingUnknown {
			if levelDiff > 0 {
				levelOrdering = LevelOrderingIncreasing
			} else {
				levelOrdering = LevelOrderingDecreasing
			}
			continue
		}

		if !levelOrdering.IsSafe(levelDiff) {
			return false
		}
	}

	return true
}

type Reports []ReportLevels

func (reports Reports) CountSafe(useDampener bool) uint {
	var numSafe uint = 0

	for _, reportLevels := range reports {
		if reportLevels.IsSafe(-1) {
			numSafe += 1
			continue
		}

		if useDampener {
			for idx, _ := range reportLevels {
				if reportLevels.IsSafe(idx) {
					numSafe += 1
					break
				}
			}
		}

	}

	return numSafe
}

func ParseReports(reader io.Reader) (Reports, error) {
	var reports Reports

	scanner := bufio.NewScanner(reader)
	reportLine := 1

	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Fields(line)
		if len(parts) > 0 {
			var levels []uint16
			for levelIdx, part := range parts {
				level, err := strconv.ParseUint(part, 10, 16)
				if err != nil {
					return nil, fmt.Errorf("unexpected level (%s) on line=%d at=%d", part, reportLine, levelIdx)
				}
				levels = append(levels, uint16(level))
			}
			reports = append(reports, ReportLevels(levels))
		}
		reportLine += 1
	}

	return reports, nil
}
