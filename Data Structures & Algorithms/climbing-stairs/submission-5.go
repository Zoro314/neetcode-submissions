
var memo []int

func climbStairs(n int) int {
	memo = make([]int, n+1)
    return climb(n)
}

func climb(n int) int {
	if n == 0 {
		return 1
	}
	if n < 0 {
		return 0
	}
	
	if memo[n] > 0 {
		return memo[n]
	}
	c1 := climb(n-1)
	c2 := climb(n-2)
	memo[n] = c1 + c2
	
	return c1 + c2
}
