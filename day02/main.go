package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type Report struct {
	Levels []uint16
}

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

func (report *Report) IsSafe() bool {
	var prevLevel *uint16

	levelOrdering := LevelOrderingUnknown

	for _, currLevel := range report.Levels {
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

type Reports []Report

func (reports Reports) countSafe() uint {
	var numSafe uint = 0
	for _, report := range reports {
		if report.IsSafe() {
			numSafe += 1
		}
	}
	return numSafe
}

func parseReports(file *os.File) (Reports, error) {
	var reports []Report

	scanner := bufio.NewScanner(file)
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
			reports = append(reports, Report{Levels: levels})
		}
		reportLine += 1
	}
	return reports, nil
}

func main() {
	log.SetPrefix("day02")
	log.SetFlags(0)

	if len(os.Args) < 2 {
		_, _ = fmt.Fprintln(os.Stderr, "usage: day02 <input-file>")
		os.Exit(1)
	}

	path := os.Args[1]

	file, err := os.Open(path)
	if err != nil {
		log.Fatalf("Failed to open file: %v", err)
	}
	defer file.Close()

	reports, err := parseReports(file)
	if err != nil {
		log.Fatalf("Failed to parse file: %v, caused by: %v", path, err)
	}

	log.Printf("part 1: countSafeReports=%d", reports.countSafe())
}
