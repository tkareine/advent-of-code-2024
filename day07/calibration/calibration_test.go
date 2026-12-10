package calibration

import (
	"reflect"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	t.Run("example", func(t *testing.T) {
		actual, err := Parse(strings.NewReader(`
190: 10 19
3267: 81 40 27
83: 17 5
`))

		if err != nil {
			t.Errorf("Parse() err = %v", err)
			return
		}

		if !reflect.DeepEqual(actual.Equations, []Equation{
			{Result: 190, Operands: []uint64{10, 19}},
			{Result: 3267, Operands: []uint64{81, 40, 27}},
			{Result: 83, Operands: []uint64{17, 5}},
		}) {
			t.Errorf("ParseMap() actual.Equations = %v", actual.Equations)
			return
		}
	})

	tests := []struct {
		name          string
		calibrations  string
		expectedError string
	}{
		{name: "no separator between result and operands", calibrations: "191 10 91", expectedError: "at line 1: expecting single colon to separate result and operands, got 1 colon(s)"},
		{name: "colon as operand", calibrations: "191:: 10 91", expectedError: "at line 1: operand at position 1 is not an unsigned integer: :"},
		{name: "negative result", calibrations: "-191: 10 91", expectedError: "at line 1: result is not an unsigned integer: -191"},
		{name: "negative operand", calibrations: "191: 10 -91", expectedError: "at line 1: operand at position 2 is not an unsigned integer: -91"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calibrations, err := Parse(strings.NewReader(tt.calibrations))
			if err == nil {
				t.Errorf("Parse() calibrations = %v", calibrations)
				return
			}
			actualError := err.Error()
			if actualError != tt.expectedError {
				t.Errorf(`Parse() actualError = "%s" expectedError = "%s"`, actualError, tt.expectedError)
				return
			}
		})
	}
}
