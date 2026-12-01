type Node struct {
	Val int
	Prev *Node
	Next *Node
}

type MyLinkedList struct {
    Head *Node
	Tail *Node
	Size int
}


func Constructor() MyLinkedList {
    return MyLinkedList{
		nil,
		nil,
		0,
	}
}


func (this *MyLinkedList) Get(index int) int {
	// fmt.Println("Get", index)
	// this.PrintList()

    counter := 0
	cur := this.Head

	for cur != nil {
		if counter == index {
			return cur.Val
		}
		cur = cur.Next
		counter++
	}

	return -1
}


func (this *MyLinkedList) AddAtHead(val int)  {
	// fmt.Println("AddHead", val)
	// this.PrintList()

    node := &Node{
		val,
		nil,
		this.Head,
	}
	if this.Head != nil {
		this.Head.Prev = node
	}
	this.Head = node
	this.Size++

	if this.Tail == nil {
		this.Tail = node
	}
}


func (this *MyLinkedList) AddAtTail(val int)  {
	// fmt.Println("AddTail", val)
	// this.PrintList()

    node := &Node{
		val,
		this.Tail,
		nil,
	}

	if this.Tail == nil {
		this.Tail = node
	}else{
		this.Tail.Next = node
		this.Tail = node
	}

	if this.Head == nil {
		this.Head = node
	}

	this.Size++
}


func (this *MyLinkedList) AddAtIndex(index int, val int)  {
	// fmt.Println("AddAtIndex", index, val)
	// this.PrintList()

	if index > this.Size {
		return
	}

	if index == 0 {
		this.AddAtHead(val)
		return
	}

	if index == this.Size {
		this.AddAtTail(val)
		return
	}

	counter := 0
	cur := this.Head

	for cur != nil {
		if counter+1 == index {
			node := &Node{
				val,
				cur,
				cur.Next,
			}
			cur.Next.Prev = node
			cur.Next = node
			this.Size++
			return
		}

		cur = cur.Next
		counter++
	}
}

// func (this *MyLinkedList) PrintList() {
// 	cur := this.Head
// 	counter := 0
// 	for cur != nil {
// 		fmt.Print(counter, cur.Val)
// 		cur = cur.Next
// 		counter++
// 	}
// 	fmt.Println()
// }

func (this *MyLinkedList) DeleteAtIndex(index int)  {
	// fmt.Println("Delete", index)

	if index+1 > this.Size {
		return
	}

	if index == 0 {
		this.Head = this.Head.Next
		if this.Head != nil {
			this.Head.Prev = nil
		}
		this.Size--
		return
	}

	counter := 0
	cur := this.Head

	for cur != nil {
		if counter+1 == index {
			cur.Next = cur.Next.Next

			if cur.Next != nil {
				cur.Next.Prev = cur
			}

			if index+1 == this.Size {
				this.Tail = cur
			}
			
			this.Size--
			return
		}

		cur = cur.Next
		counter++
	}

	return
}


/**
 * Your MyLinkedList object will be instantiated and called as such:
 * obj := Constructor();
 * param_1 := obj.Get(index);
 * obj.AddAtHead(val);
 * obj.AddAtTail(val);
 * obj.AddAtIndex(index,val);
 * obj.DeleteAtIndex(index);
 */