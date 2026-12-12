package calibration

import (
	"fmt"
	"math"
)

type Operator uint8

const (
	OperatorNone = Operator(iota)
	OperatorAdd
	OperatorMultiply
	OperatorConcatenate
)

func (operator Operator) Eval(l, r uint64) uint64 {
	switch operator {
	case OperatorAdd:
		return l + r
	case OperatorMultiply:
		return l * r
	case OperatorConcatenate:
		return l*uint64(math.Pow(10, float64(numDigits(r)))) + r
	default:
		panic(fmt.Sprintf("Unknown operator: %v", operator))
	}
}

func numDigits(n uint64) uint64 {
	if n == 0 {
		return 1
	}
	num := uint64(0)
	for n > 0 {
		n /= 10
		num += 1
	}
	return num
}

func operatorKTuples(k int, operators []Operator) [][]Operator {
	if k < 1 {
		return [][]Operator{}
	}

	numOperators := len(operators)
	// See: https://en.wikipedia.org/wiki/Permutation#Permutations_with_repetition
	tuples := make([][]Operator, int(math.Pow(float64(numOperators), float64(k))))

	for tupleIdx := range tuples {
		seq := make([]Operator, k)
		x := tupleIdx
		for seqIdx := range k {
			// Index into `operators` by consuming the lowest
			// base-numOperators (base-2, base-3, etc…) digit of `x`
			seq[seqIdx] = operators[x%numOperators]
			x /= numOperators
		}
		tuples[tupleIdx] = seq
	}

	return tuples
}
