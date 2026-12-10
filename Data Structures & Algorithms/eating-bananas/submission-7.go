func minEatingSpeed(piles []int, h int) int {

	low := 1
	high := math.MaxInt32
	kMin := math.MaxInt32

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
			high = mid - 1
			if kMin > mid {
				kMin = mid
			}
		}
	}

	return kMin
}
