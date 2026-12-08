// Definition for a pair.
// type Pair struct {
//     Key   int
//     Value string
// }

func mergeSort(pairs []Pair) []Pair {
	if len(pairs) == 0 {
		return pairs
	}

	divide(pairs, 0, len(pairs)-1)
	return pairs
}

func divide(pairs []Pair, start int, end int){

	fmt.Println(start, end)
	if end == start {
		return
	}

	mid := (start + end)/2 
	// this is fine for 64int in GO, for 32bit int langs, we need to avoid overflow incase of adding 2 near max 32bit ints. 
	// start + (end-start)/2 is the way there.
	divide(pairs, start, mid)
	divide(pairs, mid+1, end)
	merge(pairs, start, mid, end)

	return
}

func merge(pairs []Pair, start, mid, end int){
	// fmt.Println(start, mid, end)
	arr := make([]Pair, end-mid+1)
	copy(arr, pairs[mid+1:end+1])
	p1 := mid
	p2 := end-mid-1
	p3 := end
	// fmt.Println(len(arr), len(pairs), p1, p2, p3)

	// I am filling the arr from the end, so larger element is copied first.
	// p2 compares with 0 because its a new scratchspace array.
	// p1 and p3 are pointers in the partition, so they compare with mid/start
	for ;p3 >= start; p3-- {
		if p2 < 0 || ( p1 >= start && pairs[p1].Key > arr[p2].Key) {
			pairs[p3] = pairs[p1]
			p1--
		} else {
			pairs[p3] = arr[p2]
			p2--
		}
	}
}
