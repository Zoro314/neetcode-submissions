func combinationSum(nums []int, target int) [][]int {
	
	res := make([][]int, 0)
	var helper func([]int, int, int)
	helper = func(arr []int, index, sum int) {

		// this is recursion with backtracking becoz, we need to explore combinations by including/excluding the every element at every step.
		if sum == target {
			snap := make([]int, len(arr))
			copy(snap, arr)
			res = append(res, snap)
			return
		}

		if sum > target || index == len(nums){
			// discard
			return
		}

		// since a number can be inlcuded any number of times, we have 3 choices to make at every step.
		// exclude the current num 
		helper(arr, index+1, sum)
		// include the current num
		// prune to avoid wasted recursive calls
		if sum + nums[index] <= target {
			arr = append(arr, nums[index])
			helper(arr, index+1, sum+nums[index])
		}
		// include the current num again.
		if sum + nums[index] + nums[index] <= target {
			arr = append(arr, nums[index])
			helper(arr, index, sum+nums[index]+nums[index])
		}
	}

	helper([]int{}, 0, 0)
	return res
}
