package reports

import (
	"strings"
	"testing"
)

func TestCountSafe(t *testing.T) {
	type args struct {
		useDampener bool
	}
	tests := []struct {
		name     string
		reports  string
		args     args
		expected uint
	}{
		{name: "increasing levels", reports: "1 2 3", args: args{false}, expected: 1},
		{name: "decreasing levels", reports: "3 2 1", args: args{false}, expected: 1},
		{name: "duplicate levels", reports: "1 1 1", args: args{false}, expected: 0},
		{name: "level diff too high", reports: "1 5", args: args{false}, expected: 0},
		{name: "level diff too low", reports: "5 1", args: args{false}, expected: 0},
		{name: "duplicate levels with dampener", reports: "20 21 24 24", args: args{true}, expected: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reports, err := ParseReports(strings.NewReader(tt.reports))
			if err != nil {
				t.Errorf("failed to parse reports: %v", err)
			}
			if actual := reports.CountSafe(tt.args.useDampener); actual != tt.expected {
				t.Errorf("CountSafe() actual=%v, expected=%v", actual, tt.expected)
			}
		})
	}
}
