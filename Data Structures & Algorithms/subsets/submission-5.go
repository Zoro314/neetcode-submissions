func subsets(nums []int) [][]int {


	res := make([][]int, 0)
	var helper func([]int, int)
	helper = func(arr []int, index int) {
		// at every step we will include the current element and proceed
		// we will exclude the current elemetn and proceed.
		// these 2 are the only opotions possible to produce all possible combinations

		//base case
		if index > len(nums) - 1 {
			snapshot := make([]int, len(arr))
			copy(snapshot, arr)
			res = append(res, snapshot)
			return
		}

		// include and proceed
		arr = append(arr, nums[index])
		helper(arr, index+1)

		// exclude and proceed 
		// this would be the backtracking step.
		arr = arr[:len(arr)-1]
		helper(arr, index+1)
	}

	helper([]int{}, 0)
	return res
}
