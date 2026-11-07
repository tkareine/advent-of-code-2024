package pageinstructions

import (
	"reflect"
	"testing"
)

func TestPageUpdates_correctOrder(t *testing.T) {
	followingPages := FollowingPages{
		47: {53, 13, 61, 29},
		75: {29, 53, 47, 61},
		29: {13},
		61: {13, 53, 29},
		53: {29, 13},
		97: {13, 61, 47, 29, 53, 75},
	}
	tests := []struct {
		name                string
		pageUpdates         PageUpdates
		expectedPageUpdates PageUpdates
	}{
		{
			name:                "empty",
			pageUpdates:         PageUpdates{},
			expectedPageUpdates: PageUpdates{},
		},
		{
			name:                "swap first",
			pageUpdates:         PageUpdates{75, 97, 47, 61, 53},
			expectedPageUpdates: PageUpdates{97, 75, 47, 61, 53},
		},
		{
			name:                "swap last",
			pageUpdates:         PageUpdates{61, 13, 29},
			expectedPageUpdates: PageUpdates{61, 29, 13},
		},
		{
			name:                "swap many",
			pageUpdates:         PageUpdates{97, 13, 75, 29, 47},
			expectedPageUpdates: PageUpdates{97, 75, 47, 29, 13},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actualPageUpdates := tt.pageUpdates.correctOrder(followingPages)
			if !reflect.DeepEqual(actualPageUpdates, tt.expectedPageUpdates) {
				t.Errorf("correctOrder() = %v, want = %v", actualPageUpdates, tt.expectedPageUpdates)
			}
		})
	}
}
