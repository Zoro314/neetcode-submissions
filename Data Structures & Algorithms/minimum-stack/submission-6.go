// Review
// Good:
//  - Parallel min stack gives O(1) Push/Pop/Top/GetMin, which is the standard solution
//  - Each min-stack entry holds the minimum at that depth, so Pop stays trivial and duplicates cannot break it
//  - The worked example in the comment documents the invariant well
//  - No defensive branches, because the problem guarantees valid calls
// Could be better:
//  - Pushing only when val <= current min (and popping the min stack only when it equals the popped value) saves space when the minimum rarely changes
//  - Capacity 5 is arbitrary
//  - Exported field names (Stack, MStack) are unnecessary in Go
//  - Push could be shortened by computing the min and appending once
// Complexity: All ops O(1), Space O(n)

type MinStack struct {
	Stack []int
	MStack []int
}

func Constructor() MinStack {
	stack := make([]int, 0, 5)
	minStack := make([]int, 0, 5)
	return MinStack {
		stack,
		minStack,
	}
}

func (this *MinStack) Push(val int) {
	this.Stack = append(this.Stack, val)
	if len(this.MStack) > 0 {
		// MinStack is not a stack of ordered numbers with the lowest on Top
		// Its a stack of the lowest value (min) at every push.
		// Stack     - 3, 2, 4, 5, 1, 0, 1
		// MinStack  - 3, 2, 2, 2, 1, 0, 0
		currentMin := this.MStack[len(this.MStack)-1]
		if currentMin < val {
			this.MStack = append(this.MStack, currentMin)	
		}else{
			this.MStack = append(this.MStack, val)	
		}
	}else{
		this.MStack = append(this.MStack, val)
	}
}

func (this *MinStack) Pop() {
	this.Stack = this.Stack[:len(this.Stack)-1]
	this.MStack = this.MStack[:len(this.MStack)-1]
}

func (this *MinStack) Top() int {
	return this.Stack[len(this.Stack)-1]
}

func (this *MinStack) GetMin() int {
	return this.MStack[len(this.MStack)-1]
}
