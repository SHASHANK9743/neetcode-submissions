func largestRectangleArea(heights []int) int {
	n := len(heights)
	leftShorter := make([]int, n)  // nearest shorter index on the left, -1 if none
	rightShorter := make([]int, n) // nearest shorter index on the right, n if none
	stack := []int{}               // indices, heights increasing bottom → top

	// left → right: find the nearest shorter bar on the left
	for i := 0; i < n; i++ {
		for len(stack) > 0 && heights[stack[len(stack)-1]] >= heights[i] {
			stack = stack[:len(stack)-1]
		}
		if len(stack) == 0 {
			leftShorter[i] = -1
		} else {
			leftShorter[i] = stack[len(stack)-1]
		}
		stack = append(stack, i)
	}

	// right → left: find the nearest shorter bar on the right
	stack = stack[:0]
	for i := n - 1; i >= 0; i-- {
		for len(stack) > 0 && heights[stack[len(stack)-1]] >= heights[i] {
			stack = stack[:len(stack)-1]
		}
		if len(stack) == 0 {
			rightShorter[i] = n
		} else {
			rightShorter[i] = stack[len(stack)-1]
		}
		stack = append(stack, i)
	}

	best := 0
	for i, h := range heights {
		width := rightShorter[i] - leftShorter[i] - 1
		if area := h * width; area > best {
			best = area
		}
	}
	return best
}