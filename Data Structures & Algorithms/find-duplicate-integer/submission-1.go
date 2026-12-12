func findDuplicate(nums []int) int {
	freq_map := make(map[int]bool)
	for _, val := range nums {
		_, ok := freq_map[val]
		if ok {
			return val
		} else {
			freq_map[val] = true
		}
	}
	return -1
}