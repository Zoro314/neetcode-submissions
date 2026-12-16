type TreeNode struct {
	Key int
	Val int
	Left *TreeNode
	Right *TreeNode
}

type TreeMap struct {
	Root *TreeNode
}

func NewTreeMap() *TreeMap {
	return &TreeMap {
		nil,
	}
}

func (tm *TreeMap) Insert(key, val int) {

	node := &TreeNode {
			key,
			val,
			nil,
			nil,
		}
	if tm.Root == nil {
		tm.Root = node
		return
	}

	cur := tm.Root
	for cur != nil {
		if key == cur.Key {
			// key already exists, update it
			cur.Val = val
			return
		}
		if key < cur.Key {
			if cur.Left == nil {
				cur.Left = node
				return
			}
			cur = cur.Left
		} else {
			if cur.Right == nil {
				cur.Right = node
				return
			}
			cur = cur.Right
		} 
	}
}

func (tm *TreeMap) Get(key int) int {
	cur := tm.Root
	for cur != nil {
		if key == cur.Key {
			return cur.Val
		}
		if key < cur.Key {
			cur = cur.Left
		} else {
			cur = cur.Right
		}
	}

	return -1
}

func (tm *TreeMap) GetMin() int {
	if tm.Root == nil {
		return -1
	}

	cur := tm.Root
	for cur.Left != nil {
		cur = cur.Left
	}

	return cur.Val
}

func (tm *TreeMap) GetMax() int {
	if tm.Root == nil {
		return -1
	}

	cur := tm.Root
	for cur.Right != nil {
		cur = cur.Right
	}

	return cur.Val
}

func (tm *TreeMap) Remove(key int) {
	tm.Root = tm.removeNode(tm.Root, key)
}

func (tm *TreeMap) removeNode(root *TreeNode, key int) *TreeNode {

	if root == nil {
		return root
	}

	if root.Key == key {

		// case 1 - the node to be deleted has no children
		if root.Left == nil && root.Right == nil {
			return nil
		}

		// case 2 - node has one children
		if root.Left == nil {
			return root.Right
		} else if root.Right == nil {
			return root.Left
		}

		// case 3 - node has both the children, in that case, replace the node with the inorder successor. i.e left most node of the right child.
		parent := root
		cur := root.Right
		for cur.Left != nil {
			parent = cur
			cur = cur.Left
		}

		// replace the node to be deleted with the successor
		root.Val = cur.Val
		root.Key = cur.Key
		// attach the only possible remaining right child to its parent
		if parent.Left == cur {
			parent.Left = cur.Right
		} else {
			parent.Right = cur.Right
		}

		return root
	}

	if key < root.Key {
		root.Left = tm.removeNode(root.Left, key)
	} else {
		root.Right = tm.removeNode(root.Right, key)
	}

	return root
}

func (tm *TreeMap) GetInorderKeys() []int {
	res := make([]int, 0)
	return tm.inorder(tm.Root, res)
}

func (tm *TreeMap) inorder(root *TreeNode, arr []int) []int {
	if root == nil {
		return arr
	}

	arr = tm.inorder(root.Left, arr)
	arr = append(arr, root.Key)
	arr = tm.inorder(root.Right, arr)

	return arr
}
