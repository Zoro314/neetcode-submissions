/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func rightSideView(root *TreeNode) []int {
	
	queue := make([]*TreeNode, 0) // make is not required if len and cap are not needed
	res := make([]int, 0)

	if root == nil {
		return res
	}

	queue = append(queue, root)
	for len(queue) > 0 {
		levelLength := len(queue)
		// capture only the last node of a level. Last node is visible from the right
		res = append(res, queue[levelLength - 1].Val)
		for i := 0; i < levelLength; i++ {
			node := queue[i]
			queue[i] = nil

			if node.Left != nil {
				queue = append(queue, node.Left)
			}
			if node.Right != nil {
				queue = append(queue, node.Right)
			}
		}
		queue = queue[levelLength:]
	}	

	return res
}
