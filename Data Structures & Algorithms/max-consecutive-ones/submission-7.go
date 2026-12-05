// Review
// Good:
//  - Single pass with a streak counter that resets on 0, which is the optimal approach
//  - O(1) extra space and no extra data structures
// Could be better:
//  - max shadows the Go 1.21 builtin; use best or longest
//  - Update the max inside the nums[i] == 1 branch to skip the comparison on zeros
//  - for _, v := range nums is slightly cleaner than indexing
// Complexity: Time O(n), Space O(1)

func findMaxConsecutiveOnes(nums []int) int {

	k := 0
	max := 0
	for i := range nums {

		if nums[i] == 1 {
			k++
		} else {
			k = 0
		}

		if k > max {
			max = k
		}
	}

	return max
}
