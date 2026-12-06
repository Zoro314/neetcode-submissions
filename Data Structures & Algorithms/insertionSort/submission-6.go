// Definition for a pair.
// type Pair struct {
//     Key   int
//     Value string
// }

func insertionSort(pairs []Pair) [][]Pair {

	res := make([][]Pair, 0)

	if len(pairs) == 0 {
		return res
	}

	for i := 0; i < len(pairs)-1; i++ {
		snapshot := make([]Pair, len(pairs))
		copy(snapshot, pairs)
		res = append(res, snapshot)
		for j := i+1; j > 0 && pairs[j].Key < pairs[j-1].Key; j-- {
			tmp := pairs[j]
			pairs[j] = pairs[j-1]
			pairs[j-1] = tmp
		}
	}

	snapshot := make([]Pair, len(pairs))
	copy(snapshot, pairs)
	res = append(res, snapshot)
	return res
}
