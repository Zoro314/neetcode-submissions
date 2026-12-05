// Review
// Good:
//  - Doubly linked list is a natural fit: Visit and the pointer updates are O(1)
//  - Visit sets Next = nil on the new node and links Current.Next to it, which drops all forward history in one step
//  - Back/Forward stop at the ends instead of walking off the list, and Current only updates on the final node
// Could be better:
//  - Head and Tail fields are never read, so they are dead weight
//  - Back/Forward use a counter with two break conditions; for steps > 0 && cur.Prev != nil { ... } says it directly
//  - A slice plus a current index is simpler and makes Back/Forward O(1): Visit truncates to cur+1 and appends, Back/Forward clamp the index
//  - Not gofmt'd (mixed spaces/tabs, }else{)
// Complexity: Visit O(1); Back/Forward O(steps) here (O(1) with a slice); Space O(n)

type Node struct {
	Val string
	Prev *Node
	Next *Node	
}

type BrowserHistory struct {
	Head *Node
	Tail *Node
	Current *Node
}


func Constructor(homepage string) BrowserHistory {
    node := &Node {
		homepage,
		nil,
		nil,
	}

	return BrowserHistory {
		node,
		node,
		node,
	}
}

func (this *BrowserHistory) Visit(url string)  {
    node := &Node{
		url,
		this.Current, // add the node to the history by linking it to the current node
		nil, // forward history is cleared, linear traversal, no tree/graph paths
	}

	this.Current.Next = node // this is what effectively adds the new node to the history and clears the forward history
	this.Current = node // set the current active node to the newly visited url
	this.Tail = node // All forward history is reset
}


func (this *BrowserHistory) Back(steps int) string {
    cur := this.Current
	counter := steps
	for counter > -1 {
		if counter == 0 || cur.Prev == nil{
			this.Current = cur
			break
		}
		cur = cur.Prev
		counter--
	}

	return cur.Val
}


func (this *BrowserHistory) Forward(steps int) string {
    cur := this.Current
	counter := 0
	for counter <= steps {
		if counter == steps || cur.Next == nil{
			this.Current = cur
			break
		}
		cur = cur.Next
		counter++
	}

	return cur.Val
}


/**
 * Your BrowserHistory object will be instantiated and called as such:
 * obj := Constructor(homepage);
 * obj.Visit(url);
 * param_2 := obj.Back(steps);
 * param_3 := obj.Forward(steps);
 */