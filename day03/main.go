package main

import (
	"fmt"
	"io"
	"log"
	"os"

	"github.com/tkareine/advent-of-code-2024/day03/instructions"
)

func main() {
	log.SetPrefix("day03: ")
	log.SetFlags(0)

	if len(os.Args) < 2 {
		log.Fatal("Usage: day03 <input-file>")
	}

	path := os.Args[1]

	file, err := os.Open(path)
	if err != nil {
		log.Fatalf("Failed to open file: %v", err)
	}
	defer file.Close()

	sum, err := instructions.SumMuls(file, false)
	if err != nil {
		log.Fatalf("Failed to parse file: %v, caused by: %v", path, err)
	}

	fmt.Printf("Part 1, sum of all multiplications:\t%d\n", sum)

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		log.Fatalf("Failed to rewind the input file: %v", err)
	}

	sum, err = instructions.SumMuls(file, true)
	if err != nil {
		log.Fatalf("Failed to parse file: %v, caused by: %v", path, err)
	}

	fmt.Printf("Part 2, sum of enabled multiplications:\t%d\n", sum)
}
