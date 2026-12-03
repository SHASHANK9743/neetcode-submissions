func searchMatrix(matrix [][]int, target int) bool {
	vertical_low := 0
	vertical_high := len(matrix) - 1

	for vertical_low <= vertical_high {
		mid := (vertical_low + vertical_high) / 2
		if matrix[mid][0] == target {
			return true
		} else if target > matrix[mid][0] {
			if target <= matrix[mid][len(matrix[mid])-1] {
				horizontal_low := 0
				horizontal_high := len(matrix[mid]) - 1
				for horizontal_low <= horizontal_high {
					inner_mid := (horizontal_low + horizontal_high) / 2
					if matrix[mid][inner_mid] == target {
						return true
					} else if target > matrix[mid][inner_mid] {
						horizontal_low = inner_mid + 1
					} else {
						horizontal_high = inner_mid - 1
					}
				}
			}
			vertical_low = mid + 1
		} else {
			vertical_high = mid - 1
		}
	}
	return false
}
