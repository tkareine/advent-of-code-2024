package main

import (
	"fmt"
	"log"
	"os"

	"github.com/tkareine/advent-of-code-2024/day02/reports"
	"github.com/tkareine/advent-of-code-2024/support"
)

func main() {
	log.SetPrefix("day02: ")
	log.SetFlags(0)

	if len(os.Args) < 2 {
		log.Fatal("Usage: day02 <input-file>")
	}

	path := os.Args[1]

	file, err := os.Open(path)
	if err != nil {
		log.Fatalf("Failed to open file: %v", err)
	}
	defer file.Close()

	reps, err := reports.ParseReports(file)
	if err != nil {
		log.Fatalf("Failed to parse file: %v, caused by: %v", path, err)
	}

	duration := support.MeasureTime()
	count := reps.CountSafe(false)
	fmt.Printf("Part 1, count safe (without dampener):\t%d\t(duration %v)\n", count, duration())

	duration = support.MeasureTime()
	count = reps.CountSafe(true)
	fmt.Printf("Part 2, count safe (with dampener):\t%d\t(duration %v)\n", count, duration())
}
