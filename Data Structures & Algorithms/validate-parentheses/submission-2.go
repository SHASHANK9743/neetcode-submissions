func isValid(s string) bool {
	if len(s)%2 != 0 {
		return false
	}
	_OPEN_TO_CLOSE_MAPPINGS := make(map[string]string)
	_OPEN_TO_CLOSE_MAPPINGS["("] = ")"
	_OPEN_TO_CLOSE_MAPPINGS["{"] = "}"
	_OPEN_TO_CLOSE_MAPPINGS["["] = "]"

	_stack := []string{}

	for _, char := range s {
		_, ok := _OPEN_TO_CLOSE_MAPPINGS[string(char)]
		if ok {
			_stack = append(_stack, string(char))
		} else {
			if len(_stack) == 0 {
				return false
			}
			closing, _ := _OPEN_TO_CLOSE_MAPPINGS[_stack[len(_stack)-1]]
			if closing != string(char) {
				return false
			} else {
				_stack = _stack[:len(_stack)-1]
			}
		}
	}
	if len(_stack) != 0 {
		return false
	} else {
		return true
	}
}