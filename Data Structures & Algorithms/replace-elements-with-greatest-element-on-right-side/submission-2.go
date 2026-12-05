// Review
// Good:
//  - Right-to-left scan with a running max is the optimal approach
//  - Done in place, and the comment explains the -1 requirement for the last element
//  - Correctly saves the old value before overwriting it
// Could be better:
//  - The tmp swap can be: cur := arr[i]; arr[i] = max; if cur > max { max = cur }
//  - max shadows the Go 1.21 builtin
//  - arr[n-1] panics on an empty slice (the constraints exclude it)
// Complexity: Time O(n), Space O(1)

func replaceElements(arr []int) []int {

	// lets scan the array from n -> 0
	n := len(arr)
	max := arr[n-1]
	// problem requires the last element to be set to -1
	arr[n-1] = -1

	for i := n - 2; i >= 0; i-- {

		if arr[i] <= max {
			arr[i] = max
		} else {
			tmp := max
			max = arr[i]
			// even the current no. is greater, it is replaced with the greatest no. on the right
			arr[i] = tmp
		}
	}

	return arr
}