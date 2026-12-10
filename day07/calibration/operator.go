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
)

var Operators = []Operator{OperatorAdd, OperatorMultiply}

func (operator Operator) Eval(l, r uint64) uint64 {
	switch operator {
	case OperatorAdd:
		return l + r
	case OperatorMultiply:
		return l * r
	default:
		panic(fmt.Sprintf("Unknown operator: %v", operator))
	}
}

func operatorKTuples(k int) [][]Operator {
	if k < 1 {
		return [][]Operator{}
	}

	numOperators := len(Operators)
	// See: https://en.wikipedia.org/wiki/Permutation#Permutations_with_repetition
	tuples := make([][]Operator, int(math.Pow(float64(numOperators), float64(k))))

	for tupleIdx := range tuples {
		seq := make([]Operator, k)
		x := tupleIdx
		for seqIdx := range k {
			// Index into Operators by consuming the lowest base-numOperators digit of `x`
			seq[seqIdx] = Operators[x%numOperators]
			x /= numOperators
		}
		tuples[tupleIdx] = seq
	}
	return tuples
}
