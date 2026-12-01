func dailyTemperatures(temperatures []int) []int {
	type Temperature struct {
		temperature int
		pos         int
	}
	stack := make([]Temperature, 0)
	result := make([]int, len(temperatures))
	stack = append(stack, Temperature{temperature: temperatures[0], pos: 0})
	for idx := 1; idx < len(temperatures); {
		if len(stack) == 0 || temperatures[idx] <= stack[len(stack)-1].temperature {
			stack = append(stack, Temperature{temperature: temperatures[idx], pos: idx})
			idx = idx + 1
		} else {
			result[stack[len(stack)-1].pos] = idx - stack[len(stack)-1].pos
			stack = stack[:len(stack)-1]
		}
	}
	return result
}