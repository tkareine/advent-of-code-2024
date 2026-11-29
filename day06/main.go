package main

import (
	"fmt"
	"log"
	"os"
	"runtime"

	"github.com/tkareine/advent-of-code-2024/day06/guardmap"
	"github.com/tkareine/advent-of-code-2024/support"
)

func main() {
	log.SetPrefix("day06: ")
	log.SetFlags(0)

	if len(os.Args) < 2 {
		log.Fatal("Usage: day06 <input-file>")
	}

	path := os.Args[1]

	file, err := os.Open(path)
	if err != nil {
		log.Fatalf("Failed to open file: %v", err)
	}
	defer file.Close()

	guardMap, err := guardmap.ParseMap(file)

	if err != nil {
		log.Fatalf("Failed to parse %s: %v", path, err)
	}

	maxParallelism := runtime.GOMAXPROCS(0)
	log.Printf("Max parallelism: %d", maxParallelism)

	duration := support.MeasureTime()
	numDistinctVisitedPoints := guardMap.NumDistinctGuardVisitedPoints()
	fmt.Printf("Part 1: num distinct guard visited positions:\t%d\t(duration %v)\n", numDistinctVisitedPoints, duration())

	duration = support.MeasureTime()
	numLoopObstructions := guardMap.NumObstructionsToLoopGuard(maxParallelism)
	fmt.Printf("Part 2: num obstructions to loop guard:\t\t%d\t(duration %v)\n", numLoopObstructions, duration())
}
