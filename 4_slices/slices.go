package slices

func Sum(numbers []int) int {
	var sum int
	for _, num := range numbers {
		sum += num
	}

	return sum
}

func SumAll(slicesToSum ...[]int) []int {
	sums := make([]int, 0, len(slicesToSum))

	for _, slice := range slicesToSum {
		sums = append(sums, Sum(slice))
	}

	return sums
}

func SumAllTails(slicesToSum ...[]int) []int {
	sums := make([]int, 0, len(slicesToSum))

	for _, slice := range slicesToSum {
		var sum int
		if len(slice) > 0 {
			sum = Sum(slice[1:])
		}

		sums = append(sums, sum)
	}

	return sums
}
