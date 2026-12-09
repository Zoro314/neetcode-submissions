// Definition for a pair.
// type Pair struct {
//     Key   int
//     Value string
// }

func QuickSort(pairs []Pair) []Pair {
	if len(pairs) == 0 {
		return pairs
	}

	partition(pairs, 0, len(pairs)-1)
	return pairs
}

func partition(pairs []Pair, start, end int) {

	// start == end can work, but code crashes if one of them go out of bounds.
	// so end-start <= 0 works better
	if end - start <= 0 {
		return
	}

	pivot := q_sort(pairs, start, end)
	partition(pairs, start, pivot-1)
	partition(pairs, pivot+1, end)
	return
}

func q_sort(pairs []Pair, start, end int) int {

	ptr := start
	for i := start; i < end; i++ {
		// last element is the key
		if pairs[i].Key < pairs[end].Key {
			pairs[ptr], pairs[i] = pairs[i], pairs[ptr]
			ptr++
		}
	}

	// move the key to the correct pivot position before all the elements that are greater, i.e. to the middle
	pairs[ptr], pairs[end] = pairs[end], pairs[ptr]
	
	return ptr
}
