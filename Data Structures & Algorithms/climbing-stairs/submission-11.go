
// recursive solution
func climbStairs(n int) int {
	
	memo := make([]int, n+1) // A 1D slice is enough to store all values for n inputs
	var helper func(int) int
	helper = func(n int) int {

		if n == 0 {
			return 1
		}

		if n > 0 {
			val := memo[n]
			if val <= 0 {
				ways := helper(n-2) + helper(n-1)
				memo[n] = ways
				return ways
			}
			return val
		}

		return 0
	}

	return helper(n)
}
