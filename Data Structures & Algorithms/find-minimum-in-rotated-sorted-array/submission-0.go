func findMin(nums []int) int {
	if len(nums) == 1 {
		return nums[0]
	}
	i := 0
	j := len(nums) - 1
	for i <= j {
		if nums[i] < nums[j] {
			return nums[i]
		} else {
			if (i+j)%2 == 0 {
				mid := (i + j) / 2
				if nums[i] > nums[mid] {
					j = mid
				} else {
					i = mid
				}
			} else {
				mid_l := (i + j) / 2
				mid_r := ((i + j) / 2) + 1
				if nums[mid_l] > nums[mid_r] {
					return nums[mid_r]
				}
				if nums[i] > nums[mid_l] {
					j = mid_l
				} else if nums[mid_r] > nums[j] {
					i = mid_r
				}
			}
		}
	}
	return -1
}