func searchMatrix(matrix [][]int, target int) bool {

	targetRow := -1
	low := 0
	high := len(matrix) - 1
	mid := 0

	for low <= high {
		mid = low + (high-low)/2
		if target < matrix[mid][0] {
			high = mid - 1
			continue
		}
		if target > matrix[mid][len(matrix[mid])-1] {
			low = mid + 1
			continue
		}
		if target >= matrix[mid][0] && target <= matrix[mid][len(matrix[mid])-1] {
			targetRow = mid
			break
		}
	}

	if targetRow < 0 {
		// target not found
		return false
	}

	// find the target within the Row
	low = 0
	high = len(matrix[targetRow]) - 1

	for low <= high {
		mid = low + (high-low)/2
		if target == matrix[targetRow][mid] {
			return true
		}
		if target > matrix[targetRow][mid] {
			low = mid + 1
			continue
		}
		if target < matrix[targetRow][mid] {
			high = mid - 1
		}
	}

	return false
}
