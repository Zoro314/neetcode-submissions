/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
 
func deleteNode(root *TreeNode, key int) *TreeNode {

	if root == nil {
		return root
	}

	if root.Val == key {
		return delete_(root)
	}
	
	if key < root.Val {
		root.Left = deleteNode(root.Left, key)
	} else {
		// using parent based pointer adjustments is tricky, return assignments are simpler
		root. Right = deleteNode(root.Right, key)
	}

	return root
}

func delete_(node *TreeNode) *TreeNode {

	// case 1 - no children
	if node.Left == nil && node.Right == nil {
		return nil // node deleted.
	}

	// case 2 - 1 children
	if node.Left != nil && node.Right == nil {
		return node.Left
	} else if node.Right != nil && node.Left == nil {
		return node.Right
	}

	// case 3 = 2 children
	// return the inorder successor - in-order successor is the left-most node in the right subtree of the target node
	parent := node
	cur := node.Right
	for cur.Left != nil {
		parent = cur
		cur = cur.Left
	}

	node.Val = cur.Val
	if parent.Left == cur {
		parent.Left = cur.Right
	} else {
		parent.Right = cur.Right
	}
	
	return node
}