package pageinstructions

import (
	"reflect"
	"testing"
)

func TestPageInstructions_PartitionUpdatesByCorrectOrder(t *testing.T) {
	tests := []struct {
		name                   string
		pageInstructions       PageInstructions
		expectedCorrectOrder   []PageUpdates
		expectedIncorrectOrder []PageUpdates
	}{
		{
			name: "empty",
			pageInstructions: PageInstructions{
				FollowingPages: FollowingPages{},
				PageUpdates:    []PageUpdates{},
			},
			expectedCorrectOrder:   []PageUpdates{},
			expectedIncorrectOrder: []PageUpdates{},
		},
		{
			name: "non-empty",
			pageInstructions: PageInstructions{
				FollowingPages: FollowingPages{
					47: {53, 13, 61, 29},
					75: {29, 53, 47, 61},
					29: {13},
					61: {13, 53, 29},
					53: {29, 13},
					97: {13, 61, 47, 29, 53, 75},
				},
				PageUpdates: []PageUpdates{
					{75, 47, 61, 53, 29},
					{75, 97, 47, 61, 53},
				},
			},
			expectedCorrectOrder:   []PageUpdates{{75, 47, 61, 53, 29}},
			expectedIncorrectOrder: []PageUpdates{{75, 97, 47, 61, 53}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actualCorrectOrder, actualIncorrectOrder := tt.pageInstructions.PartitionUpdatesByCorrectOrder()
			if !reflect.DeepEqual(actualCorrectOrder, tt.expectedCorrectOrder) {
				t.Errorf("PartitionUpdatesByCorrectOrder() actualCorrectOrder = %v, expectedCorrectOrder %v", actualCorrectOrder, tt.expectedCorrectOrder)
			}
			if !reflect.DeepEqual(actualIncorrectOrder, tt.expectedIncorrectOrder) {
				t.Errorf("PartitionUpdatesByCorrectOrder() actualIncorrectOrder = %v, expectedIncorrectOrder %v", actualIncorrectOrder, tt.expectedIncorrectOrder)
			}
		})
	}
}
