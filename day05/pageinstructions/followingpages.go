package pageinstructions

type FollowingPages map[Page][]Page

func (fp FollowingPages) CorrectPartitionUpdates(pageUpdates []PageUpdates) []PageUpdates {
	result := make([]PageUpdates, len(pageUpdates))
	for idx, pu := range pageUpdates {
		result[idx] = pu.correctOrder(fp)
	}
	return result
}
