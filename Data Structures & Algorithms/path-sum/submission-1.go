/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func hasPathSum(root *TreeNode, targetSum int) bool {

	if root == nil {
		return false
	}

	// Leaf node is a node without children
	if root.Left == nil && root.Right == nil {
		if targetSum - root.Val == 0 {
			return true
		} else {
			return false	
		}
	}

	return hasPathSum(root.Right, targetSum - root.Val) || hasPathSum(root.Left, targetSum - root.Val)
}
