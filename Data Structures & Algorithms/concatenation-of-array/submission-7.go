// Review
// Good:
//  - Preallocates exactly 2n, so there is no append growth
//  - One pass writes both halves, and indexing is safe because both writes stay within 2n
//  - Builds a new slice, so the input is never aliased or mutated
// Could be better:
//  - copy(arr, nums); copy(arr[n:], nums) says the same thing more idiomatically
//  - append(nums, nums...) is shorter but can alias the caller's backing array when cap > len, so avoid it here
// Complexity: Time O(n), Space O(n) for the output

// https://neetcode.io/problems/concatenation-of-array/question
func getConcatenation(nums []int) []int {

	n := len(nums)
	arr := make([]int, 2*n)

	for i, val := range nums {
		arr[i] = val
		arr[i+n] = val
	}

	return arr
}
