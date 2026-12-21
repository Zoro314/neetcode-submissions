/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func hasPathSum(root *TreeNode, targetSum int) bool {

	targetFound := false
	var helper func(*TreeNode, int)
	helper = func(node *TreeNode, sum int) {
		if targetFound || node == nil {
			return
		}

		// Leaf node is a node without children
		if node.Left == nil && node.Right == nil {
			if sum - node.Val == 0 {
				targetFound = true
				return
			}
		}

		helper(node.Right, sum - node.Val)
		helper(node.Left, sum - node.Val)
	}

	helper(root, targetSum)
	return targetFound
}
