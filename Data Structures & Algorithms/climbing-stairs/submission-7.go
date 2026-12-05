
// recursive solution
func climbStairs(n int) int {
	
	memo := map[int]int{}
	var helper func(int) int
	helper = func(n int) int {

		if n == 0 {
			return 1
		}

		if n > 0 {
			val, ok := memo[n] 
			if !ok {
				ways := helper(n-2) + helper(n-1)
				memo[n]=ways
				return ways
			}
			return val
		}

		return 0
	}

	return helper(n)
}
