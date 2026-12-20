/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func buildTree(preorder []int, inorder []int) *TreeNode {
	
	var helper func(int, int, int) *TreeNode
	helper = func(pindex, istart, iend int) *TreeNode {
		// base case
		if pindex > len(inorder) - 1 || iend < istart {
			return nil
		}

		root := &TreeNode {
			preorder[pindex],
			nil,
			nil,
		}
		rootIndex := findNode(inorder, preorder[pindex])
		root.Left = helper(pindex+1, istart, rootIndex-1)
		// claculate the start of the tree traversal from the right child - offset the traversal of the tree startign from the left child
		pindex_r := ( pindex + 1 ) + (rootIndex - istart)
		root.Right = helper(pindex_r, rootIndex+1, iend)

		return root
	}

	if len(preorder) == 0 {
		return nil
	}

	return helper(0, 0, len(inorder)-1)
}

func findNode(arr []int, key int) int {
	// just returns the index of the val in the array
	for i := 0; i < len(arr); i++ {
		if arr[i] == key {
			return i
		}
	}

	return -1
}
