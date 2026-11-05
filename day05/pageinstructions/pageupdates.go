package pageinstructions

import "slices"

type PageUpdates []Page

func (pu PageUpdates) isInOrder(followingPages map[Page][]Page) bool {
	for earlierPageIdx, earlierPage := range pu {
		laterPages := followingPages[earlierPage]
		for idx := range earlierPageIdx {
			if slices.Contains(laterPages, pu[idx]) {
				return false
			}
		}
	}
	return true
}
