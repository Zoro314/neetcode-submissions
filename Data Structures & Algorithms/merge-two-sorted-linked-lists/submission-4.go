// Review
// Good:
//  - Relinks the existing nodes, so no allocations and O(1) extra space
//  - Looping on && and then attaching the leftover list in one step avoids per-iteration nil checks
//  - Early returns handle the empty-list cases
// Could be better:
//  - A dummy node removes the empty-list checks and the head-selection block, which duplicates the loop body
//  - list1.Val < list2.Val sends ties to list2; use <= to keep list1's equal values first and preserve stability
//  - The two trailing ifs can be one if/else
// Complexity: Time O(n+m), Space O(1)

/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func mergeTwoLists(list1 *ListNode, list2 *ListNode) *ListNode {
	
	var head *ListNode
	if list1 == nil {
		return list2
	}
	if list2 == nil {
		return list1
	}

	// set a Node as Head
	if list1.Val < list2.Val {
		head = list1
		list1 = list1.Next
	}else{
		head = list2
		list2 = list2.Next
	}
	
	cur := head
	for list1 != nil && list2 != nil {

		if list1.Val < list2.Val {
			cur.Next = list1
			list1 = list1.Next
		}else{
			cur.Next = list2
			list2 = list2.Next
		}
		cur = cur.Next
	}

	// one of the list finished earlier and the other is still pending.
	if list1 != nil {
		cur.Next = list1
	}

	if list2 != nil {
		cur.Next = list2
	}
	
	return head
}
