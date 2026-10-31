package main

import (
	"fmt"
	"log"
	"os"
	"runtime"

	"github.com/tkareine/advent-of-code-2024/day04/wordgrid"
	"github.com/tkareine/advent-of-code-2024/support"
)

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

	wordGrid, err := wordgrid.Parse(file)
	if err != nil {
		log.Fatalf("Failed to parse %s: %v", path, err)
	}

	maxParallelism := runtime.GOMAXPROCS(0)
	log.Printf("Max parallelism: %d", maxParallelism)

	duration := support.MeasureTime()
	count := wordGrid.CountWords(wordgrid.Word("XMAS"), maxParallelism)
	fmt.Printf("Part 1: count XMAS:\t%d\t(duration %v)\n", count, duration())

	duration = support.MeasureTime()
	count = wordGrid.CountCrossedWords(wordgrid.Word("MAS"))
	fmt.Printf("Part 2: count X-MAS:\t%d\t(duration %v)\n", count, duration())
}
