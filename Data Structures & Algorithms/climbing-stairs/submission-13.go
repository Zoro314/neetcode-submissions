// Review
// Good:
//  - Correct: base case n == 0 returns 1 and n < 0 returns 0, which models "ways to land exactly on the top" cleanly
//  - Memoization turns the exponential Fibonacci-style recursion into a single pass over each n
//  - Memo is a flat slice sized n+1, which is faster than a map and the comment explains why it's enough
// Could be better:
//  - The helper parameter n shadows the outer n; rename it to i or step
//  - Control flow is roundabout: check i < 0 first, then i == 0, then memo, so the unreachable-looking final return 0 disappears
//  - memo[i] <= 0 as the "not computed" sentinel works only because every real answer is >= 1; say so in a comment or use > 0 as the hit check
//  - Uses O(n) stack plus O(n) memo, but the recurrence only needs the previous two values: an iterative loop with two variables is O(1) space
//  - Calling helper(n-2) first makes the recursion dive about n/2 frames before any memo hit; ordering is harmless here but helper(n-1) first reads more naturally
// Complexity: Time O(n), Space O(n) (memo + recursion stack); iterative two-variable version is O(n) time, O(1) space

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
