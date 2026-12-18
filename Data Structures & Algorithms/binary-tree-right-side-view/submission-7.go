/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */


// DFS based solution

func rightSideView(root *TreeNode) []int {
    arr := []int{}
	dfs(root, &arr, 1)
	return arr
}

func dfs(root *TreeNode, arr *[]int, level int) {

	if root == nil {
		return
	}

	// lets visit right node first, since the rightmost alone is what we need.
	// this is similar to the Kth smallest node or the smallest node.
	// But the Tree in the problem is not a BST, just a BT

	// We only need the single right most node per level, so use a level counter
	// and see if a node is picked on a level already.
	if len(*arr) < level {
		*arr = append(*arr, root.Val)
	}
	// move right only
	dfs(root.Right, arr, level + 1)
	dfs(root.Left, arr, level + 1)
	return
}
