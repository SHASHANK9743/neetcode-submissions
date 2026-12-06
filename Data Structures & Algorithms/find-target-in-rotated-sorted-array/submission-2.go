func search(nums []int, target int) int {
	if len(nums) == 1 {
		if nums[0] == target {
			return 0
		} else {
			return -1
		}
	}
	i := 0
	j := len(nums) - 1
	for i < j {

		if (i+j)%2 == 0 {
			mid := (i + j) / 2
			// Check if the current mid is the target element.
			if nums[mid] == target {
				return mid
			}
			if nums[i] < nums[mid] && nums[mid] < nums[j] {
				// Array is not rotated
				if target > nums[mid] && target <= nums[j] {
					// Targat is in upper portion
					i = mid
				} else {
					// target is in lower portion
					j = mid
				}
			} else if nums[i] < nums[mid] {
				if target < nums[mid] && target >= nums[i] {
					j = mid
				} else {
					i = mid
				}
			} else {
				if target > nums[mid] && target <= nums[j] {
					i = mid
				} else {
					j = mid
				}
			}
		} else {
			mid_l := (i + j) / 2
			mid_r := ((i + j) / 2) + 1
			// Check if the Left Mid element is the target
			if nums[mid_l] == target {
				return mid_l
			}
			// Check if the Right Mid element is the target
			if nums[mid_r] == target {
				return mid_r
			}
			// Check if both left and right side arrays are sorted
			// which indicates the rotating break point is around the mid.
			if nums[i] < nums[mid_l] && nums[mid_r] < nums[j] {
				// If target is less than nums[mid_l], which means target
				// may be in the lower portion of array.
				if target < nums[mid_l] && target >= nums[i] {
					j = mid_l
				} else {
					// Target will be in the upper portion of the array.
					i = mid_r
				}
			} else {
				// If both arrays are not sorted then check which one is and
				// based on that check the location of target.
				if nums[i] < nums[mid_l] {
					// Left array is sorted.
					if target < nums[mid_l] && target >= nums[i] {
						// target is in lower portion of sub array
						j = mid_l
					} else {
						// target is in upper portion of array
						i = mid_r
					}
				} else {
					// Upper array is sorted
					if target > nums[mid_r] && target <= nums[j] {
						// target is in upper portion of subarray
						i = mid_r
					} else {
						j = mid_l
					}
				}
			}
		}
	}
	return -1

}