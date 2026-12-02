package main

import (
	"advent26"
)

func main() {
	input := advent26.ReadInputOfDay(2)
	partOne(input)
	partTwo(input)
}

const farmland = "roygbv"
const farmlandLength = len(farmland)

func partOne(input string) {

	mapping := make(map[rune]int)
	for i, char := range farmland {
		mapping[char] = i
	}

	position := 0
	distance := 0

	for _, instruction := range input {
		if mapping[instruction] == position {
			distance += farmlandLength
		} else if mapping[instruction] > position {
			distance += mapping[instruction] - position
			position = mapping[instruction]
		} else {
			distance += farmlandLength - (position - mapping[instruction])
			position = mapping[instruction]
		}
	}

	println(distance)
}

func partTwo(input string) {
	bucket := make(map[rune]int)

	for _, instruction := range input {
		bucket[instruction]++
	}

	position := 0
	distance := 0

	for range input {
		for i := range farmlandLength {
			newPosition := advent26.SafeGetWrapAround(position-i, farmlandLength)
			runValue := rune(farmland[newPosition])
			if bucket[runValue] > 0 {
				bucket[runValue]--
				position = newPosition
				distance += farmlandLength - i
				break
			}
		}
	}
	println(distance)
}
