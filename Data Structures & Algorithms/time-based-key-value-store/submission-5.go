type Node struct {
	timestamp int
	value     string
}

type TimeMap struct {
	member map[string][]Node
}

func Constructor() TimeMap {
	return TimeMap{
		member: make(map[string][]Node),
	}
}

func (this *TimeMap) Set(key string, value string, timestamp int) {
	_, ok := this.member[key]
	if ok {
		this.member[key] = append(this.member[key], Node{timestamp: timestamp, value: value})
	} else {
		this.member[key] = []Node{{timestamp: timestamp, value: value}}
	}
}

func (this *TimeMap) Get(key string, timestamp int) string {
	val, ok := this.member[key]
	if ok {
		i := 0
		j := len(val) - 1
		var mid int
		for i <= j {
			mid = (i + j) / 2
			if timestamp == val[mid].timestamp {
				return val[mid].value
			} else if timestamp > val[mid].timestamp {
				i = mid + 1
			} else {
				j = mid - 1
			}
		}
		if val[mid].timestamp <= timestamp {
			return val[mid].value
		} else if mid-1 >= 0 && val[mid-1].timestamp <= timestamp {
			return val[mid-1].value
		} else {
			return ""
		}
	} else {
		return ""
	}
}