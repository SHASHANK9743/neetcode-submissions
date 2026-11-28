func checkIfSolved(map1 map[string]int, map2 map[string]int) bool {
	for k1, v1 := range map1 {
		v2, ok := map2[k1]
		if ok {
			if v1 > v2 {
				return false
			}
		} else {
			return false
		}
	}
	return true
}

func minWindow(s string, t string) string {
	if len(t) > len(s) {
		return ""
	}
	window := len(t)
	freq_map := make(map[string]int)
	min_string := ""
	for _, v := range t {
		_, ok := freq_map[string(v)]
		if ok {
			freq_map[string(v)] = freq_map[string(v)] + 1
		} else {
			freq_map[string(v)] = 1
		}
	}
	i := 0
	j := i + window
	l := 0
	temp_freq_map := make(map[string]int)
	for i < len(s) && j <= len(s) {
		temp_substring := s[i:j]
		// fmt.Println(temp_substring)
		if l == 0 {
			for _, v := range temp_substring {
				_, ok := temp_freq_map[string(v)]
				if ok {
					temp_freq_map[string(v)] = temp_freq_map[string(v)] + 1
				} else {
					temp_freq_map[string(v)] = 1
				}
			}
		}
		l = l + 1
		if checkIfSolved(freq_map, temp_freq_map) {
			// fmt.Println("Solved", temp_substring, freq_map, temp_freq_map)
			if len(min_string) == 0 || (len(temp_substring) < len(min_string)) {
				min_string = temp_substring
			}
			if temp_freq_map[string(s[i])] == 1 {
				delete(temp_freq_map, string(s[i]))
			} else {
				temp_freq_map[string(s[i])] = temp_freq_map[string(s[i])] - 1
			}
			i = i + 1
		} else {
			if j >= len(s) {

			} else {
				// fmt.Println("Not Solved", temp_substring, freq_map, temp_freq_map)
				_, ok := temp_freq_map[string(s[j])]
				if ok {
					temp_freq_map[string(s[j])] = temp_freq_map[string(s[j])] + 1
				} else {
					temp_freq_map[string(s[j])] = 1
				}
			}
			j = j + 1
		}
	}
	return min_string
}