/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func kthSmallest(root *TreeNode, k int) int {
	
	// An inorder traversal of a BST produces a sorted asc order of elements.
	// traverse inorder upto K
	_, val := kLimitInorder(root, k)
	return val
}

func kLimitInorder(root *TreeNode, k int) (int, int) {

	// only traverse upto K > 0
	// base case, stops recursion
	if root == nil || k < 0 {
		return k, -1
	}

	counter, val := kLimitInorder(root.Left, k)
	if val != -1 {
		return counter, val
	}
	// we visit the node and k decrements only when visiting the node.
	if counter - 1 == 0 {
		return counter - 1, root.Val
	}
	// value bubble up to the top
	return kLimitInorder(root.Right, counter - 1)
}
