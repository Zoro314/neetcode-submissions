/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func insertIntoBST(root *TreeNode, val int) *TreeNode {
	return insert(root, val)
}

func insert(node *TreeNode, val int) *TreeNode {

	newNode := &TreeNode{
		val,
		nil,
		nil,
	}

	if node == nil {
		return newNode
	}

	if node.Val > val {
		if node.Left == nil { // golang passes pointers by value, so assigning to node will not work, so it needs to be assigned via the parent and passed via the parent.
			node.Left = newNode
		}else{
			insert(node.Left, val)
		}
	} else {
		if node.Right == nil {
			node.Right = newNode
		} else {
			insert(node.Right, val)
		}
	}
	
	return node
}
