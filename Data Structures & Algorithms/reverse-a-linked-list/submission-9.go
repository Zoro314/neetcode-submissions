// Review
// Good:
//  - Recursive version with a (prev, cur) accumulator is correct and shows the recursive framing
//  - Base case (cur.Next == nil) is handled before dereferencing, and the nil-head guard is needed here
//  - No debug output left in
// Could be better:
//  - Go does not optimise tail calls, so this uses O(n) stack; the iterative three-pointer version is O(1) space and safer on very long lists
//  - A top-level helper function reads easier than a var-declared closure
// Complexity: Time O(n), Space O(n) call stack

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

	var rev func(prev, cur *ListNode) *ListNode
	rev = func(prev, cur *ListNode) *ListNode {
		
		if cur.Next == nil {
			cur.Next = prev
			return cur // base condition, wtvr this returns becomes the ultimate answer at line 29 since this is a linear recursion.
		}

		next := cur.Next
		cur.Next = prev
		return rev(cur, next)
	}

	return rev(nil, head)
}
