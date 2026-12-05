// Review
// Good:
//  - Classic two-pointer in-place overwrite: k is the write index, the loop is the read index
//  - Single pass, preserves relative order, and returns k as the problem requires
// Could be better:
//  - Swapping the last element into place (read from the end) does fewer writes when few elements match and order does not matter
//  - Naming: write or k is fine, but a short comment on what k means would help
// Complexity: Time O(n), Space O(1)

func removeElement(nums []int, val int) int {

	k := 0
	for _, num := range nums {
		if num != val {
			nums[k] = num
			k++
		}
	}

	return k
}
