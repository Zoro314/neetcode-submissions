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
	// simulate queue pop
	// empty the buffer queue to avoid stale entries
	this.Q2 = make([]int, 0, 5)
	for i:=len(this.Q1)-1; i>=0; i-- {
		this.Q2 = append(this.Q2, this.Q1[i])
	}

	// access the top (last) element
	val := this.Q2[0]

	if len(this.Q2) > 1 { // there are more elements other than the Top element
		this.Top_ = this.Q2[1] // update the Top
	}

	this.Q2 = this.Q2[1:] // remove the top popped element
	// move the elements back to the primary queue
	this.Q1 = make([]int, 0, 5)
	for i:=len(this.Q2)-1; i>=0; i-- {
		this.Q1 = append(this.Q1, this.Q2[i])
	}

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
