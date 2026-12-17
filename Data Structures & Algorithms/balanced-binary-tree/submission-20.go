/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func isBalanced(root *TreeNode) bool {
    
	return checkHeightBalance(root) != -1
}

func checkHeightBalance(root *TreeNode) int {
	// return the height balance of the children as well as the max height to carry upward
	if root == nil {
		return 0
	}

	lHeight := checkHeightBalance(root.Left) 
	rHeight := checkHeightBalance(root.Right)
	maxHeight := 0
	if lHeight > rHeight {
		maxHeight = lHeight
	} else {
		maxHeight = rHeight
	}

	if lHeight == -1 || rHeight == -1 {
		return -1
	}

	if (lHeight - rHeight) > 1 || (lHeight - rHeight) < -1 {
		return -1
	}

	return 1 + maxHeight
}
