package calibration

import "testing"

func TestEquation_HasSolution(t *testing.T) {
	tests := []struct {
		name     string
		result   uint64
		operands []uint64
		expected bool
	}{
		{
			name:     "1 operand, solvable trivially",
			result:   191,
			operands: []uint64{191},
			expected: true,
		},
		{
			name:     "1 operand, not solvable",
			result:   191,
			operands: []uint64{192},
			expected: false,
		},
		{
			name:     "2 operands, not solvable",
			result:   191,
			operands: []uint64{10, 19},
			expected: false,
		},
		{
			name:     "2 operands, solvable (add)",
			result:   11,
			operands: []uint64{5, 6},
			expected: true,
		},
		{
			name:     "2 operands, solvable (multiply)",
			result:   25,
			operands: []uint64{5, 5},
			expected: true,
		},
		{
			name:     "2 operands, solvable (concatenate)",
			result:   156,
			operands: []uint64{15, 6},
			expected: true,
		},
		{
			name:     "3 operands, solvable",
			result:   3267,
			operands: []uint64{81, 40, 27},
			expected: true,
		},
		{
			name:     "3 operands, not solvable",
			result:   3268,
			operands: []uint64{81, 40, 27},
			expected: false,
		},
	}
	operators := []Operator{OperatorAdd, OperatorMultiply, OperatorConcatenate}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			equation := Equation{
				Result:   tt.result,
				Operands: tt.operands,
			}
			if actual := equation.HasSolution(operators); actual != tt.expected {
				t.Errorf("HasSolution() = %v, expected = %v", actual, tt.expected)
			}
		})
	}
}
