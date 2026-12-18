func max_in_slice(input_slice []int) int {
	max_number := -1
	for _, v := range input_slice {
		max_number = max(v, max_number)
	}
	return max_number
}

func sum_of_slice(input_slice []int) int {
	total_sum := 0
	for _, v := range input_slice {
		total_sum = total_sum + v
	}
	return total_sum
}

func characterReplacement(s string, k int) int {
	max_len := 1
	if len(s) == 1 {
		return max_len
	}
	i := 0
	j := i + 1
	freq := make([]int, 26)
	freq[s[i]-65] = freq[s[i]-65] + 1
	freq[s[j]-65] = freq[s[j]-65] + 1
	for i < len(s) && j < len(s) {
		if i == j {
			j = j + 1
			if j != len(s) {
				freq[s[j]-65] = freq[s[j]-65] + 1
			}
			continue
		}
		sum_till_now := sum_of_slice(freq)
		max_freq := max_in_slice(freq)
		if (sum_till_now - max_freq) <= k {
			max_len = max(j-i+1, max_len)
			j = j + 1
			if j != len(s) {
				freq[s[j]-65] = freq[s[j]-65] + 1
			}
		} else {
			freq[s[i]-65] = freq[s[i]-65] - 1
			i = i + 1
		}
	}
	return max_len
}