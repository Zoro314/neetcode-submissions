func combinationSum(nums []int, target int) [][]int {
	sort.Ints(nums)
	res := [][]int{}
	var dfs func(start, remaining int, path []int)
	dfs = func(start, remaining int, path []int) {
		if remaining == 0 {
			snap := make([]int, len(path))
			copy(snap, path)
			res = append(res, snap)
			return
		}
		for i := start; i < len(nums); i++ {
			if nums[i] > remaining {
				break
			}
			dfs(i, remaining-nums[i], append(path, nums[i]))
		}
	}
	dfs(0, target, []int{})
	return res
}