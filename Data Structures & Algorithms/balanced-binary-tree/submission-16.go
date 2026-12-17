/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func maxHeight(node *TreeNode) int {
	if node == nil {
		return 0
	}

	lHeight := maxHeight(node.Left)
	rHeight := maxHeight(node.Right)

	if lHeight == -1 || rHeight == -1 {
		return -1
	}
	if (lHeight - rHeight) > 1 || (lHeight - rHeight) < -1 {
		return -1
	}

	if lHeight > rHeight {
		return lHeight + 1
	}else {
		return rHeight + 1
	}
}

func isBalanced(root *TreeNode) bool {
    return maxHeight(root) != -1
}
