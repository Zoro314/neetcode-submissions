func sortColors(nums []int) {
	bucket := make([]int, 3)
	for _, val := range nums {
		bucket[val]++
	}

	fmt.Println("bucket", bucket)

	ptr := 0
	// use the bucket sort approach, since there are only 3 known elements and they need to be grouped.
	for i, val := range bucket {
		index := ptr
		fmt.Println(index, val + index, i, val)
		for j := index; j < (val + index); j++ {
			nums[j] = i
			ptr++
		}
	}
}
