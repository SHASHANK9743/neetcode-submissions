func carFleet(target int, position []int, speed []int) int {
	if len(position) == 1 {
		return 1
	}
	fleet := 1
	type Car struct {
		position int
		speed    int
	}
	cars := make([]Car, 0)
	for idx := 0; idx < len(position); idx++ {
		cars = append(cars, Car{position: position[idx], speed: speed[idx]})
	}
	sort.Slice(cars, func(i, j int) bool { return cars[i].position < cars[j].position })
	stack := make([]Car, 0)
	stack = append(stack, Car{position: cars[len(cars)-1].position, speed: cars[len(cars)-1].speed})
	idx := len(cars) - 2
	for idx > -1 {
		if cars[idx].speed <= stack[len(stack)-1].speed {
			fleet = fleet + 1
			stack = append(stack, Car{position: cars[idx].position, speed: cars[idx].speed})
		} else {
			if float64(target-cars[idx].position)/float64(cars[idx].speed) <= float64(target-stack[len(stack)-1].position)/float64(stack[len(stack)-1].speed) {
				// stack = stack[:len(stack)-1]
				// stack = append(stack, Car{position: cars[idx].position, speed: cars[idx].speed})
			} else {
				fleet = fleet + 1
				stack = append(stack, Car{position: cars[idx].position, speed: cars[idx].speed})
			}
		}
		idx = idx - 1
	}

	return fleet
}
