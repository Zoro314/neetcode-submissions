/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func rightSideView(root *TreeNode) []int {
	
	queue := make([]*TreeNode, 0)
	res := make([]int, 0)

	if root == nil {
		return res
	}

	queue = append(queue, root)
	for len(queue) > 0 {
		levelLength := len(queue)
		// capture only the last node of a level, that gives U the right side view.
		res = append(res, queue[levelLength - 1].Val)
		for i := 0; i < levelLength; i++ {
			var zero *TreeNode
			node := queue[0]
			queue[0] = zero
			queue = queue[1:]

			if node.Left != nil {
				queue = append(queue, node.Left)
			}
			if node.Right != nil {
				queue = append(queue, node.Right)
			}
		}
	}

	return res
}
