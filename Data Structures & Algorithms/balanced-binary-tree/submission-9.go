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

func checkBalance(root *TreeNode) (bool, int) {
	if root == nil {
		return true, 0
	}
	// return the longest height at every node, and set the balanced var false if the height is imabalanced, no need to check further
	bal := true
	lbal, lHeight := checkBalance(root.Left)
	rbal, rHeight := checkBalance(root.Right)

	if !(lbal && rbal) { // the subnodes are unbalanced, no need to calculate further
		return false, -1 
	}

	if lHeight >= rHeight {
		if (lHeight - rHeight) > 1 {
			bal = false
		}
		return bal, 1 + lHeight
	} else {
		if (rHeight - lHeight) > 1 {
			bal = false
		}
		return bal, 1 + rHeight
	}
}

