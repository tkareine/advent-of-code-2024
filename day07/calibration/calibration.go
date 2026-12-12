package calibration

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/tkareine/advent-of-code-2024/support"
)

type Calibrations struct {
	Equations []Equation
}

func Parse(reader io.Reader) (Calibrations, error) {
	equations := make([]Equation, 0)

	scanner := bufio.NewScanner(reader)
	lineNum := 0

	for scanner.Scan() {
		lineNum += 1

		line := strings.TrimSpace(scanner.Text())

		if len(line) < 1 {
			continue
		}

		equation, err := parseEquation(line)

		if err != nil {
			return Calibrations{}, fmt.Errorf("at line %d: %s", lineNum, err)
		}

		equations = append(equations, equation)
	}

	return Calibrations{Equations: equations}, nil
}

func (calibrations Calibrations) SumSolvableEquations(maxParallelism int, operators []Operator) uint64 {
	var sum atomic.Uint64
	workQueue := make(chan Equation, maxParallelism)
	var wg sync.WaitGroup

	worker := func(workId uint, equation Equation) {
		if equation.HasSolution(operators) {
			sum.Add(equation.Result)
		}
	}

	wg.Go(func() {
		support.Parallelize(maxParallelism, workQueue, worker)
	})

	wg.Go(func() {
		for _, equation := range calibrations.Equations {
			workQueue <- equation
		}
		close(workQueue)
	})

	wg.Wait()

	return sum.Load()

}
