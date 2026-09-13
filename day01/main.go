package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

type LocationIds struct {
	Left  []int
	Right []int
}

func parseLocationIds(file *os.File) (*LocationIds, error) {
	var lefts []int
	var rights []int

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Fields(line)
		if len(parts) > 2 {
			return nil, fmt.Errorf("unexpected number of numbers (%d) on line: %v", len(parts), line)
		}
		left, err := strconv.Atoi(parts[0])
		if err != nil {
			return nil, err
		}
		lefts = append(lefts, left)
		right, err := strconv.Atoi(parts[1])
		if err != nil {
			return nil, err
		}
		rights = append(rights, right)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	if len(lefts) != len(rights) {
		return nil, fmt.Errorf("number of left (%d) and right (%d) numbers are not equal", len(lefts), len(rights))
	}

	return &LocationIds{Left: lefts, Right: rights}, nil
}

func sumDistances(ids *LocationIds) int {
	lefts := slices.Sorted(slices.Values(ids.Left))
	rights := slices.Sorted(slices.Values(ids.Right))

	sum := 0
	for idx := range lefts {
		l := lefts[idx]
		r := rights[idx]
		var distance int
		if l > r {
			distance = l - r
		} else {
			distance = r - l
		}
		sum += distance
	}
	return sum
}

func sumSimilarityScore(ids *LocationIds) int {
	rightIdCounts := map[int]int{}

	for _, r := range ids.Right {
		rightIdCounts[r] += 1
	}

	sum := 0
	for _, l := range ids.Left {
		sum += l * rightIdCounts[l]
	}
	return sum
}

func main() {
	log.SetPrefix("day01: ")
	log.SetFlags(0)

	if len(os.Args) < 2 {
		log.Fatal("Usage: day01 <input-file>")
	}

	path := os.Args[1]

	file, err := os.Open(path)
	if err != nil {
		log.Fatalf("Failed to open file: %v", err)
	}
	defer file.Close()

	ids, err := parseLocationIds(file)
	if err != nil {
		log.Fatalf("Failed to parse file: %v, caused by: %v", path, err)
	}

	fmt.Printf("Part 1, distanceSum=%d\n", sumDistances(ids))
	fmt.Printf("Part 2, similarityScore=%d\n", sumSimilarityScore(ids))
}
