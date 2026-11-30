type MinStack struct {
	Stack []int
	Min []int
}

func Constructor() MinStack {
	stack := make([]int, 0, 5)
	min := make([]int, 0, 5)
	return MinStack{
		stack,
		min,
	}
}

func (this *MinStack) Push(val int) {
	this.Stack = append(this.Stack, val)
	if len(this.Min) > 0 {
		currentMin := this.Min[len(this.Min)-1]
		if currentMin <= val {
			this.Min = append(this.Min, currentMin)	
		}else{
			this.Min = append(this.Min, val)	
		}
	}else{
		this.Min = append(this.Min, val)
	}
}

func (this *MinStack) Pop() {
	if len(this.Stack) > 0 {
		this.Stack = this.Stack[:len(this.Stack)-1]
	}
	if len(this.Min) > 0 {
		this.Min = this.Min[:len(this.Min)-1]
	}
}

func (this *MinStack) Top() int {
	if len(this.Stack) > 0 {
		return this.Stack[len(this.Stack)-1]
	}
	return 0
}

func (this *MinStack) GetMin() int {
	// get the top of the Min stack
	return this.Min[len(this.Min)-1]
}
