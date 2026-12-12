package main

import (
	"fmt"
	"log"
	"os"
	"runtime"

	"github.com/tkareine/advent-of-code-2024/day07/calibration"
	"github.com/tkareine/advent-of-code-2024/support"
)

func main() {
	log.SetPrefix("day07: ")
	log.SetFlags(0)

	if len(os.Args) < 2 {
		log.Fatal("Usage: day07 <input-file>")
	}

	path := os.Args[1]

	file, err := os.Open(path)
	if err != nil {
		log.Fatalf("Failed to open file: %v", err)
	}
	defer file.Close()

	calibrations, err := calibration.Parse(file)

	if err != nil {
		log.Fatalf("Failed to parse %s: %v", path, err)
	}

	maxParallelism := runtime.GOMAXPROCS(0)
	log.Printf("Max parallelism: %d", maxParallelism)

	duration := support.MeasureTime()
	sumSolvableEquations := calibrations.SumSolvableEquations(maxParallelism, []calibration.Operator{calibration.OperatorAdd, calibration.OperatorMultiply})
	fmt.Printf("Part 1: sum solvable equations (2 operators):\t%d\t(duration %v)\n", sumSolvableEquations, duration())

	duration = support.MeasureTime()
	sumSolvableEquations = calibrations.SumSolvableEquations(maxParallelism, []calibration.Operator{calibration.OperatorAdd, calibration.OperatorMultiply, calibration.OperatorConcatenate})
	fmt.Printf("Part 2: sum solvable equations (3 operators):\t%d\t(duration %v)\n", sumSolvableEquations, duration())
}
