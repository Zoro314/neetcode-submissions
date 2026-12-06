func merge(nums1 []int, m int, nums2 []int, n int) {

	for i := 0; i < n; i++ {
		nums1[i+m] = nums2[i] // nums1 has enough space to fit nums2
		for j := m+i; j > 0 && nums1[j] < nums1[j-1]; j-- {
			nums1[j], nums1[j-1] = nums1[j-1], nums1[j]
		}
	}
}
