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

func (pu PageUpdates) correctOrder(followingPages FollowingPages) PageUpdates {
	result := make(PageUpdates, len(pu))
	copy(result, pu)
OuterLoop:
	for earlierPageIdx := 0; earlierPageIdx < len(result); earlierPageIdx += 1 {
		//fmt.Printf("earlierPageIdx=%d result=%v\n", earlierPageIdx, result)
		earlierPage := result[earlierPageIdx]
		laterPages := followingPages[earlierPage]
		for idx := range earlierPageIdx {
			for _, laterPage := range laterPages {
				if result[idx] == laterPage {
					//fmt.Printf("  idx=%d laterPage=%d\n", idx, laterPage)
					copy(result[idx+1:], result[idx:earlierPageIdx])
					result[idx] = earlierPage
					earlierPageIdx = idx
					continue OuterLoop
				}
			}
		}
	}
	return result
}
