/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func buildTree(preorder []int, inorder []int) *TreeNode {

	cachemap := make(map[int]int)
	for k, v := range inorder {
		cachemap[v] = k
	}
	
	var helper func(int, int, int) *TreeNode
	helper = func(pindex, istart, iend int) *TreeNode {

		if istart > iend {
			return nil
		}

		root := &TreeNode {
			preorder[pindex],
			nil,
			nil,
		}

		rootIndex := cachemap[preorder[pindex]]
		root.Left = helper(pindex + 1, istart, rootIndex-1)
		pindex_r := (pindex + 1) + rootIndex - istart
		root.Right = helper(pindex_r, rootIndex+1, iend)

		return root
	}

	return helper(0, 0, len(inorder)-1)
}
