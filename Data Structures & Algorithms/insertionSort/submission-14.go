// Definition for a pair.
// type Pair struct {
//     Key   int
//     Value string
// }

func insertionSort(pairs []Pair) [][]Pair {

	res := make([][]Pair, 0, len(pairs))
	// capacity = len(pairs) coz we will produce snapshots only for  [ i = 0 -> len(pairs) ]
	for i, _ := range pairs {
		for j := i; j > 0 && pairs[j].Key < pairs[j-1].Key; j-- {
			pairs[j-1], pairs[j] = pairs[j], pairs[j-1]
		}
		snapshot := make([]Pair, len(pairs))
		copy(snapshot, pairs)
		res = append(res, snapshot)
	}

	return res
}
