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

		// return _delete(root)

		// case 1 - no children
		if root.Left == nil && root.Right == nil {
			return nil // node deleted.
		}

		// case 2 - 1 children
		if root.Left != nil && root.Right == nil {
			return root.Left
		} else if root.Right != nil && root.Left == nil {
			return root.Right
		}

		// case 3 = 2 children
		// return the inorder successor - in-order successor is the left-most node in the right subtree of the target node
		parent := root
		cur := root.Right
		for cur.Left != nil {
			parent = cur
			cur = cur.Left
		}

		root.Val = cur.Val
		// the successor can;t have a left child, but can have a right child. If it does, attach it to the parent of the successor.
    //   5                 6
    //  / \               / \
    // 3   8     →       3   8
    //    / \                /  \
    //   6   9              7    9
    //    \
    //     7	
	
		if parent.Left == cur {
			parent.Left = cur.Right
		} else {
			parent.Right = cur.Right
		}

		return root	
	}
	
	if key < root.Val {
		root.Left = deleteNode(root.Left, key)
	} else {
		// using parent based pointer adjustments is tricky, return assignments are simpler
		root.Right = deleteNode(root.Right, key)
	}

	return root
}

func delete_(node *TreeNode) *TreeNode {

	// case 1 - no children
	if node.Left == nil && node.Right == nil {
		return nil // node deleted.
	}

	// case 2 - 1 children
	if node.Right == nil {
		return node.Left
	} else if node.Left == nil {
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
	// the successor can;t have a left child, but can have a right child. If it does, attach it to the parent of the successor.
    //   5                 6
    //  / \               / \
    // 3   8     →       3   8
    //    / \                /  \
    //   6   9              7    9
    //    \
    //     7	
	
	if parent.Left == cur {
		parent.Left = cur.Right
	} else {
		parent.Right = cur.Right
	}
	
	return node
}