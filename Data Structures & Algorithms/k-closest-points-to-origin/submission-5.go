// What we need to calculate is the sorted order of the array of points from the origin (0,0). Which is, sort the elements based on the left most element as the key.

var cache map[string]float64
func kClosest(points [][]int, k int) [][]int {
	
	cache = make(map[string]float64)
	partition(points, 0, len(points)-1)
	arr := points[0:k]
	fmt.Println(arr)
	return arr
}

func euclideanDistance(x, y int) float64 {

	key := fmt.Sprintf("%d-%d", x, y)
	if val, ok := cache[key]; !ok {
		// Euclidean distance (sqrt((x1 - x2)^2 + (y1 - y2)^2)).
		val := math.Sqrt( math.Pow(float64(x - 0), 2) + math.Pow(float64(y - 0), 2))
		cache[key] = val
		return val
	} else {
		return val
	}
}

func partition(points [][]int, start, end int) {

	if end-start <= 0 {
		return
	}

	// lomuto partition
	pivot := q_sort(points, start, end)
	partition(points, start, pivot - 1)
	partition(points, pivot + 1, end)
}

func q_sort(points [][]int, start, end int) int {
	// fmt.Println("q_sort", start, end)
	ptr := start
	end_dist := euclideanDistance(points[end][0], points[end][1])
	for i := start; i < end; i++ {
		// fmt.Println("sort", points)
		if  euclideanDistance(points[i][0], points[i][1]) < end_dist { // we sort the array based on the euclidean dists
			points[i], points[ptr] = points[ptr], points[i]
			ptr++
		}
	}
	// swap the key to the pivot pos
	points[ptr], points[end] = points[end], points[ptr]

	return ptr
}


