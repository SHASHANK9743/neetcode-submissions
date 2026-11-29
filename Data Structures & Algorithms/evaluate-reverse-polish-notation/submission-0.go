func evalRPN(tokens []string) int {
	stack := []int32{}

	for _, v := range tokens {
		if string(v) == "+" || string(v) == "-" || string(v) == "*" || string(v) == "/" {
			operand1 := stack[len(stack)-1]
			operand2 := stack[len(stack)-2]
			stack = stack[:len(stack)-2]
			switch {
			case string(v) == "+":
				stack = append(stack, operand2+operand1)
			case string(v) == "*":
				stack = append(stack, operand2*operand1)
			case string(v) == "-":
				stack = append(stack, operand2-operand1)
			case string(v) == "/":
				stack = append(stack, operand2/operand1)
			}
		} else {
			val, _ := strconv.ParseInt(string(v), 10, 32)
			stack = append(stack, int32(val))
		}
	}
	return int(stack[len(stack)-1])
}