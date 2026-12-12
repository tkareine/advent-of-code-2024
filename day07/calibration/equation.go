package calibration

import (
	"fmt"
	"strconv"
	"strings"
)

type Equation struct {
	Result   uint64
	Operands []uint64
}

func parseEquation(line string) (Equation, error) {
	fields := strings.SplitN(line, ":", 2)

	if len(fields) != 2 {
		return Equation{}, fmt.Errorf("expecting single colon to separate result and operands, got %d colon(s)", len(fields))
	}

	result, err := strconv.ParseUint(fields[0], 10, 64)

	if err != nil {
		return Equation{}, fmt.Errorf("result is not an unsigned integer: %s", fields[0])
	}

	fs := strings.Fields(fields[1])

	operands := make([]uint64, len(fs))

	for idx, f := range fs {
		operand, err := strconv.ParseUint(f, 10, 64)

		if err != nil {
			return Equation{}, fmt.Errorf("operand at position %d is not an unsigned integer: %s", idx+1, f)
		}

		operands[idx] = operand
	}

	return Equation{Result: result, Operands: operands}, nil
}

func (equation Equation) HasSolution(operators []Operator) bool {
	numOperands := len(equation.Operands)

	if numOperands < 1 {
		return true
	}

	if numOperands == 1 {
		return equation.Result == equation.Operands[0]
	}

	for _, operatorTuple := range operatorKTuples(numOperands-1, operators) {
		result := equation.Operands[0]
		for operatorIdx, operator := range operatorTuple {
			result = operator.Eval(result, equation.Operands[operatorIdx+1])
		}
		if result == equation.Result {
			return true
		}
	}

	return false
}
