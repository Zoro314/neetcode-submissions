// Review
// Good:
//  - Pop uses only queue-legal operations (read the front, enqueue, dequeue), which is the point of the exercise
//  - Tracks Top_ while draining Q1, so Top and Empty are O(1)
//  - Swapping Q1 and Q2 avoids copying the elements back
//  - Rotating n-1 elements and taking the last as the popped value is the standard two-queue technique
// Could be better:
//  - Allocates a fresh slice on every Pop (Q2 = make(...) at the start, Q1 = make(...) before the swap); reuse with this.Q1, this.Q2 = this.Q2, this.Q1[:0]
//  - The Size field is unused and the capacity 5 is arbitrary
//  - A single queue is simpler: after each push, rotate the earlier n-1 elements behind the new one, so Pop and Top are plain front reads and no Top_ bookkeeping is needed
//  - Exported field names (Q1, Q2, Top_) are unnecessary in Go
// Complexity: Push O(1), Pop O(n), Top O(1), Empty O(1); Space O(n)

type MyStack struct {
	Q1 []int // primary queue
	Q2 []int // buffer queue
	Top_ int
	Size int
}

func Constructor() MyStack {
	q1 := make([]int, 0, 5)
	q2 := make([]int, 0, 5)
	return MyStack{
		q1,
		q2,
		0,
		0,
	}
}

func (this *MyStack) Push(x int) {
	this.Q1 = append(this.Q1, x)
	this.Top_ = x
}

func (this *MyStack) Pop() int {
	// simulate a dequeue on Q1 and enque on Q2
	// empty the buffer queue to avoid stale entries
	this.Q2 = make([]int, 0, 5)
	for len(this.Q1) > 1 {
		element := this.Q1[0] // access only the front
		this.Q2 = append(this.Q2, element)
		this.Q1 = this.Q1[1:]

		// keep updating the current top, end of the loop sets the correct Top
		this.Top_ = element
	}

	// access the last remaining element (Top) from the primary Queue
	val := this.Q1[0]

	// move the elements back to the primary queue
	this.Q1 = make([]int, 0, 5)
	this.Q1, this.Q2 = this.Q2, this.Q1

	return val
}

func (this *MyStack) Top() int {
	return this.Top_
}

func (this *MyStack) Empty() bool {
	return len(this.Q1) == 0
}


/**
 * Your MyStack object will be instantiated and called as such:
 * obj := Constructor();
 * obj.Push(x);
 * param2 := obj.Pop();
 * param3 := obj.Top();
 * param4 := obj.Empty();
 */
