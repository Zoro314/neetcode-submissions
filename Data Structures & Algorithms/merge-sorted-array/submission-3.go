func merge(nums1 []int, m int, nums2 []int, n int) {
	p1 := m-1 // pointer for nums1
	p2 := n-1 // pointer for nums2
	p3 := m+n-1 // pointer for nums3
	// technique : unlike insertion sort, since both the arrays are sorted - merge the arrays in a sorted order by scanning them from the highest element (last) in the array and write them to the array from the last index by comparing the elements of the array

	for ;p3 >= 0; p3-- {
		if p2 >= 0 && ( p1 < 0 || nums1[p1] < nums2[p2]) {
			nums1[p3] = nums2[p2]
			p2--
		}else{
			nums1[p3] = nums1[p1]
			p1--
		}
	}
}
