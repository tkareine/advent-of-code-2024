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
			},
		},
		{
			name: "2-tuples",
			k:    2,
			expected: [][]Operator{
				{OperatorAdd, OperatorAdd},
				{OperatorMultiply, OperatorAdd},
				{OperatorAdd, OperatorMultiply},
				{OperatorMultiply, OperatorMultiply},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := operatorKTuples(tt.k); !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("operatorKTuples() = %v, expected = %v", got, tt.expected)
			}
		})
	}
}
