func minEatingSpeed(piles []int, h int) int {
	max_val := 2147483647
	lower_bound := 1
	upper_bound := -1
	for _, v := range piles {
		if v > upper_bound {
			upper_bound = v
		}
	}
	for lower_bound <= upper_bound {
		mid := (lower_bound + upper_bound) / 2
		total_time_taken := 0
		for _, v := range piles {
			if v%mid == 0 {
				total_time_taken = total_time_taken + v/mid
			} else {
				total_time_taken = total_time_taken + v/mid + 1
			}
		}
		if total_time_taken > h {
			lower_bound = mid + 1
		} else {
			if mid < max_val {
				max_val = mid
			}
			upper_bound = mid - 1
		}
	}
	return max_val
}