/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func isBalanced(root *TreeNode) bool {
    
	if root == nil {
		return true
	}

	bal, _ := checkBalance(root)
	return bal
}

func checkBalance(root *TreeNode) (bool, float64) {
	// return the height balance of the children as well as the max height to carry upward
	if root == nil {
		return true, 0
	}

	lbal, lHeight := checkBalance(root.Left) 
	rbal, rHeight := checkBalance(root.Right)
	maxHeight := math.Max(lHeight, rHeight)

	if !(lbal && rbal) {
		return false, 1 + maxHeight
	}

	if (lHeight - rHeight) > 1 || (lHeight - rHeight) < -1 {
		return false, 1 + maxHeight
	}

	return true, 1 + maxHeight
}
