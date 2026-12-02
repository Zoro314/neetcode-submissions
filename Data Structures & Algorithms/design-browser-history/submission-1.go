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