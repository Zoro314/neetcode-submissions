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
		// case 1 - node to be deleted has no children
		if root.Left == nil && root.Right == nil {
			return nil // delete the node
		}

		// case 2 - node to be deleted has 1 children
		if root.Left == nil {
			return root.Right
		} else if root.Right == nil {
			return root.Left
		}

		// case 3 - node to be deleted has both the children. replace with the inorder successor
		parent := root
		cur := root.Right
		for cur.Left != nil {
			parent = cur
			cur = cur.Left
		}

		root.Val = cur.Val

		if parent.Left == cur {
			parent.Left = cur.Right
		} else if parent.Right == cur {
			parent.Right = cur.Right
		}

		return root
	}	

	if key < root.Val {
		root.Left = deleteNode(root.Left, key)
	}

	if key > root.Val {
		root.Right = deleteNode(root.Right, key)
	}

	return root
}
