func maxSlidingWindow(nums []int, k int) []int {
	if len(nums) == 1 {
		return nums
	}
	result := []int{}

	max_num := -10001
	for idx := 0; idx < k; idx++ {
		if nums[idx] > max_num {
			max_num = nums[idx]
		}
	}

	result = append(result, max_num)
	if len(nums) == k {
		return result
	}

	for idx := 1; idx <= len(nums)-k; idx++ {
		to_enter := nums[idx+k-1]
		to_exit := nums[idx-1]
		if to_enter > max_num {
			max_num = to_enter
			result = append(result, max_num)
		} else if to_exit == max_num {
			sub_array := nums[idx : idx+k]
			max_num = -10001
			for _, v := range sub_array {
				if v > max_num {
					max_num = v
				}
			}
			result = append(result, max_num)
		} else {
			result = append(result, max_num)
		}
	}
	return result
}