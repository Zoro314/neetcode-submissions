/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func levelOrder(root *TreeNode) [][]int {
    // level order - visit nodes level by level in L -> R order
	// queue is a natural fit. push and pops
	queue := make([]*TreeNode, 0)
	res := make([][]int, 0)

	if root == nil {
		return res
	}

	queue = append(queue, root)
	for len(queue) > 0 {
		levelLength := len(queue)
		level := make([]int, 0) // holds the node values from the current level
		for i := 0; i < levelLength; i++ {
			// capture only the nodes from the current level, the children of the nodes of teh current level get pushed to the Queue, but they are only read back in the next iter.
			var zero *TreeNode
			node := queue[0]
			queue[0] = zero // avoid mem leaks
			if node.Left != nil {
				queue = append(queue, node.Left)
			}
			if node.Right != nil {
				queue = append(queue, node.Right)
			}
			if len(queue) > 0 {
				queue = queue[1:] // dequeue the read node
			}
			level = append(level, node.Val)
		}
		res = append(res, level)
	}

	return res
}
