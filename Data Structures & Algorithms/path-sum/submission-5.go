/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

// Backtracking solution
func hasPathSum(root *TreeNode, targetSum int) bool {

	var helper func(*TreeNode, []int, int) (bool, []int)
	helper = func(node *TreeNode, path []int, sum int) (bool, []int) {
		// we explore a path and if it doesn't take us to the goal, we abandon it and backtrack.
		// THis is the difference between a Recursive vs Backtracking based solution.
		// Recursion explores all paths, Backtracking has a clear single path goal.
		
		if node == nil {
			return false, path
		}
		// basecase
		if node.Left == nil && node.Right == nil {
			if sum + node.Val == targetSum {
				path = append(path, node.Val)
				return true, path
			}

			return false, path
		}

		path = append(path, node.Val)
		var found bool
		found, path = helper(node.Left, path, sum + node.Val)
		if found {
			return true, path
		}
		found, path = helper(node.Right, path, sum + node.Val)
		if found {
			return true, path
		}

		// looks like there was no path that takes us to the goal there, backtrack and explore other solutions
		return false, path[:len(path)-1]
	}

	arr := []int{}
	found, _ := helper(root, arr, 0)
	return found
}
