/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

// Recursive solution
func reverseList(head *ListNode) *ListNode {
	
	if head == nil {
		return head
	}

	var rev func(prev, cur *ListNode) *ListNode; 
	rev = func(prev, cur *ListNode) *ListNode {
		
		if cur.Next == nil {
			cur.Next = prev
			return cur
		}

		next := cur.Next
		cur.Next = prev
		return rev(cur, next)
	}

	return rev(nil, head)
}
