/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func reverseList(head *ListNode) *ListNode {
	if head == nil {
		return head
	}

	var prev *ListNode
	prev = nil
	cur := head
	
	for cur != nil {
		next := cur.Next
		cur.Next = prev
		prev = cur
		cur = next
	}

	// LinkedList reversal TRICK //
	// In the loop above, prev captures the last node pointer( effectively becoming the head), cur captures last next value, which would always be nil
	return prev
}
