// Review
/*
*
	What can be improved

	You're sorting everything to get only k items.
	Quicksort costs O(n log n) on average, but you never need the points beyond position k ordered.
	Hint: after one partition, the pivot sits at its final index p. If you only care about the smallest k, what does p compared to k tell you, and how many of the two recursive calls do you still need?
	That's quickselect, with O(n) average time.
	Worst case is O(n²).
	The pivot is always the last element. Sorted, reverse-sorted or many equal distances input makes one side of every partition empty.
	Equal distances are the sneaky one. Your strict < never swaps ties, so ptr stays at start, and the recursion peels off one element at a time.
	Common mitigation: pick a random pivot and swap it to end before partitioning.
	Drop the sqrt and math.Pow.
	Square roots preserve ordering, so comparing x*x + y*y gives the same result.
	It avoids floating-point work, and it stays exact in integers.
	The x - 0 is also a no-op left over from the formula.
	Stale comment: "sort the elements based on the left most element as the key" doesn't describe the code. It sorts by distance from the origin.
*
*/


// What we need to calculate is the sorted order of the array of points from the origin (0,0). Which is, sort the elements based on the left most element as the key.

func kClosest(points [][]int, k int) [][]int {
	
	partitionRange(points, 0, len(points)-1, k)
	return points[0:k]
}

func euclideanDistance(x, y int) float64 {

	// Euclidean distance (sqrt((x1 - x2)^2 + (y1 - y2)^2)).
	// x2 and y2 = 0, origin
	return math.Sqrt( math.Pow(float64(x - 0), 2) + math.Pow(float64(y - 0), 2))
}

func partitionRange(points [][]int, start, end, k int) {

	if end-start <= 0 {
		return
	}

	// lomuto partition
	pivot := qSort(points, start, end)
	// partitionRange(points, start, pivot - 1)
	// partitionRange(points, pivot + 1, end)

	// quickselect, an imporvisation to quicksort, that throws away the half that is not needed. see that we only need the first K sorted items, that is an optimisation oppurtunity.
	// compare the pivot position to K and throw away the partition that is not needed.
	if k == pivot {
		// we have the required k smallest elements in a group. no need to partition further
		// the problem says, the order of the results don;t matter, so we don't need to further sort the partition, just the list of Top K is enough
		return
	}

	if k < pivot {
		partitionRange(points, start, pivot - 1, k)
		// throw away the second half, since the elements there are not needed. the pivot already separates the <pivot and >pivot numbers.
	} else {
		// we don't need to sort the left group, since the problme only wants the top K smallest elements, but order doesn;t matter.
		partitionRange(points, pivot + 1, end, k)
	}
}

func qSort(points [][]int, start, end int) int {
	// fmt.Println("q_sort", start, end)
	ptr := start
	end_dist := euclideanDistance(points[end][0], points[end][1])
	for i := start; i < end; i++ {
		// fmt.Println("sort", points)
		if  euclideanDistance(points[i][0], points[i][1]) < end_dist { // we sort the array based on the euclidean dists
			points[i], points[ptr] = points[ptr], points[i]
			ptr++
		}
	}
	// swap the key to the pivot pos
	points[ptr], points[end] = points[end], points[ptr]

	return ptr
}




