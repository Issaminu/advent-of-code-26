package main

import (
	"advent26"
	"cmp"
	"slices"
	"strconv"
	"strings"
)

func main() {
	input := advent26.ReadInputOfDay(1)
	partOne(input)
	partTwo(input)
}

func partOne(input string) {
	println(helper(input, false))
}

func partTwo(input string) {
	println(helper(input, true))
}

func helper(input string, ascending bool) int {
	lines := strings.Split(input, "\n")
	values := make(map[string]int)

	for i := range lines {
		values[lines[i]]++
	}

	pairs := make([]advent26.Pair[string, int], len(values))

	i := 0
	for k, v := range values {
		pairs[i] = advent26.Pair[string, int]{First: k, Second: v}
		i++
	}

	slices.SortFunc(pairs, func(a, b advent26.Pair[string, int]) int {
		if ascending {
			return cmp.Compare(a.Second, b.Second)
		}
		return cmp.Compare(b.Second, a.Second)
	})

	first, _ := strconv.Atoi(pairs[0].First)
	second, _ := strconv.Atoi(pairs[1].First)
	third, _ := strconv.Atoi(pairs[2].First)

	result := first * second * third

	return result
}
