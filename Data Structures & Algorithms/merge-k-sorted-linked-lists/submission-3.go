/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func mergeKLists(lists []*ListNode) *ListNode {
	if len(lists) == 0 {
		return nil
	}

	if len(lists) == 1 {
		return lists[0]
	}

	// instead of sequentially merging every list with a baselist, which causes a O(n) order more ops, consider merging the same way mergesort does, that combining 2 lists of the same size together.
	// similar to mergesort - during the merge, we merge the right list with the left and left list carries all the elements and so on recursively, bottom-up
	divideAndConquer(lists, 0, len(lists)-1)
	
	// we keep merging towards the left.
	return lists[0]
}

func divideAndConquer(lists []*ListNode, start int, end int){

	if end == start {
		// its a single list, nothing to merge
		return
	}

	mid := (start + end)/2
	divideAndConquer(lists, start, mid)
	divideAndConquer(lists, mid+1, end)
	// we are not merging array partitions here, but lists at an index recursively
	// so pick the left most indices in both the partitions always
	merge(lists, start, mid+1)
}

func merge(lists []*ListNode, list1, list2 int) {
	// fmt.Println("merging lists at indices -- ", list1, list2)
		// we have a dummy node here for convinience that points to the baselist - lists[0], that we merge all other lists with. Without this, we will need to compare and find the list with the lower Head.Val, avoids checks
	baseList := &ListNode{
		-1,
		lists[list1],
	}
	// capture the head pointers
	cur1 := baseList.Next
	cur2 := lists[list2]
	cur  := baseList
	for cur1 != nil && cur2 != nil {
		if cur1.Val < cur2.Val {
			cur.Next = cur1
			cur1 = cur1.Next
		} else {
			cur.Next = cur2
			cur2 = cur2.Next
		}
		cur = cur.Next
		// fmt.Println("cur", cur.Val, "cur1", cur1.Val, "cur2", cur2.Val)
	}

	// if one of them finishes earlier, append the other to the end of the baseList
	if cur2 != nil {
		cur.Next = cur2
	}

	if cur1 != nil {
		cur.Next = cur1
	}

	// set the base list back to its position
	lists[list1] = baseList.Next
}
