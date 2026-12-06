//Review

// What's good
// The approach is right: merge from the back, with O(m+n) time and O(1) space.
// The bounds checks are correct and in the right order.
// It handles m == 0, n == 0 and duplicates.
// You explained the technique in a comment.

// What can be improved
// Loop on j >= 0: Once nums2 is empty, the rest of nums1 is already in place. This also removes the p2 >= 0 check.
// Simpler condition: i >= 0 && nums1[i] > nums2[j] replaces the nested p2 >= 0 && (p1 < 0 || ...).
// Naming: i, j and k are the usual names here. p3 implied a third array that doesn't exist.
// Comments: One line is enough. The insertion-sort comparison can go.
// Formatting: Run gofmt. }else{ should be } else {.

func merge(nums1 []int, m int, nums2 []int, n int) {
	p1 := m-1
	p2 := n-1
	p3 := m+n-1
	// technique : unlike insertion sort, since both the arrays are sorted - merge the arrays in a sorted order by scanning them from the highest element (last) in the array and write them to the array from the last index by comparing the elements of the array

	for ;p3 >= 0; p3-- { // p2 >= 0
		if p2 >= 0 && ( p1 < 0 || nums1[p1] < nums2[p2]) {
			// p1 < 0 || nums1[p1] < nums2[p2] {
			nums1[p3] = nums2[p2]
			p2--
		} else {
			nums1[p3] = nums1[p1]
			p1--
		}
		// p3--
	}
}
