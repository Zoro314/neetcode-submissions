func minEatingSpeed(piles []int, h int) int {

	low := 1
	high := math.MinInt32
	kMin := math.MaxInt32

	// A trick check to see if K cannot go higher than the largest pile
	// looks like it works, so the searchspace doesn;t need to be the entire int32 range.
	for _, val := range piles {
		high = max(high, val)
	}

	for low <= high {
		mid := low + (high - low)/2

		// taking mid as the K value. find how many hours it takes to go through the pile
		hours := 0
		for _, val := range piles {
			if mid >= val {
				hours++
			}else{
				hours += (val + mid - 1)/mid // integer ceil division without float conversion
			}
		}

		if hours > h {
			low = mid + 1
		}

		if hours <= h {
			// you found a valid value for K, but the solution required is the minimal value of K that satisfies h. so reduce the bounds towards the minimum side of the range and continue recording the answers until there are no answers. The lowest recorded value will be the answer.
			high = mid - 1
			if kMin > mid {
				kMin = mid
			}
		}
	}

	return kMin
}
