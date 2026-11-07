package main

import (
	"fmt"
	"log"
	"os"

	"github.com/tkareine/advent-of-code-2024/day05/pageinstructions"
	"github.com/tkareine/advent-of-code-2024/support"
)

func main() {
	log.SetPrefix("day05: ")
	log.SetFlags(0)

	if len(os.Args) < 2 {
		log.Fatal("Usage: day05 <input-file>")
	}

	path := os.Args[1]

	file, err := os.Open(path)
	if err != nil {
		log.Fatalf("Failed to open file: %v", err)
	}
	defer file.Close()

	instructions, err := pageinstructions.ParsePageInstructions(file)

	if err != nil {
		log.Fatalf("Failed to parse %s: %v", path, err)
	}

	duration := support.MeasureTime()
	correctOrder, incorrectOrder := instructions.PartitionUpdatesByCorrectOrder()
	sum := sumMiddlePageNumbers(correctOrder)
	fmt.Printf("Part 1: sum middle page numbers of correctly ordered page updates:\t%d\t(duration %v)\n", sum, duration())

	duration = support.MeasureTime()
	sum = sumMiddlePageNumbers(instructions.FollowingPages.CorrectPartitionUpdates(incorrectOrder))
	fmt.Printf("Part 2: sum middle page numbers of corrected page updates:\t\t%d\t(duration %v)\n", sum, duration())
}

func sumMiddlePageNumbers(pageUpdates []pageinstructions.PageUpdates) uint32 {
	sum := uint32(0)
	for _, pu := range pageUpdates {
		sum += uint32(pu[len(pu)/2])
	}
	return sum
}
