package calibration

import (
	"reflect"
	"testing"
)

func Test_operatorKTuples(t *testing.T) {
	tests := []struct {
		name     string
		k        int
		expected [][]Operator
	}{
		{
			name:     "0-tuples",
			k:        0,
			expected: [][]Operator{},
		},
		{
			name: "1-tuples",
			k:    1,
			expected: [][]Operator{
				{OperatorAdd},
				{OperatorMultiply},
				{OperatorConcatenate},
			},
		},
		{
			name: "2-tuples",
			k:    2,
			expected: [][]Operator{
				{OperatorAdd, OperatorAdd},
				{OperatorMultiply, OperatorAdd},
				{OperatorConcatenate, OperatorAdd},
				{OperatorAdd, OperatorMultiply},
				{OperatorMultiply, OperatorMultiply},
				{OperatorConcatenate, OperatorMultiply},
				{OperatorAdd, OperatorConcatenate},
				{OperatorMultiply, OperatorConcatenate},
				{OperatorConcatenate, OperatorConcatenate},
			},
		},
	}
	operators := []Operator{OperatorAdd, OperatorMultiply, OperatorConcatenate}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := operatorKTuples(tt.k, operators); !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("operatorKTuples() = %v, expected = %v", got, tt.expected)
			}
		})
	}
}

func Test_numDigits(t *testing.T) {
	tests := []struct {
		name     string
		n        uint64
		expected uint64
	}{
		{name: "0", n: 0, expected: 1},
		{name: "1", n: 1, expected: 1},
		{name: "9", n: 9, expected: 1},
		{name: "10", n: 10, expected: 2},
		{name: "100", n: 100, expected: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if actual := numDigits(tt.n); actual != tt.expected {
				t.Errorf("numDigits() = %v, expected = %v", actual, tt.expected)
			}
		})
	}
}
