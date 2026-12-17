/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func inorderTraversal(root *TreeNode) []int {
	arr := make([]int, 0)
	return inorder(root, arr)
}

func inorder(root *TreeNode, arr []int) []int {

	if root == nil {
		return arr
	}

	arr = inorder(root.Left, arr)
	arr = append(arr, root.Val)
	arr = inorder(root.Right, arr)

	return arr
}
