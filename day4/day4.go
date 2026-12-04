package main

import (
	"advent26"
	"math"
	"strings"
)

func main() {
	input := advent26.ReadInputOfDay(4)
	partOne(input)
	partTwo(input)
}

var bestLength = math.MaxInt
var chars [26]bool

func partOne(input string) {
	lines := strings.Split(input, "\n")
	result := 0
	for _, line := range lines {

		hasInstruction := false
		for i := range line {
			if line[i] == '?' {
				continue
			}
			chars[line[i]-'a'] = true
			hasInstruction = true
		}

		if !hasInstruction {
			// this line has only "?" characters, we can pick 1 random character to use for the entirety of it.
			result++
			continue
		}

		var current string
		backtrack(&line, &current)

		result += bestLength

		bestLength = math.MaxInt
		chars = [26]bool{}
	}

	println(result)
}

// this is hella slow, but i'm leaving it here cause it's funny.
// the partTwo() version does the same thing we're trying to achieve but way faster
func backtrack(line *string, current *string) {
	if len(*current) >= bestLength || len(*current) > len(*line) {
		return
	}

	if checkIfValid(current, line) {
		bestLength = min(bestLength, len(*current))
		return
	}

	for i := range chars {
		if !chars[i] {
			// can't use current character, skipping
			continue
		}
		(*current) += string(rune('a' + i)) // inserting new character
		backtrack(line, current)

		(*current) = (*current)[:len(*current)-1] // popping newly inserted character
	}
}

func checkIfValid(instructions, line *string) bool {
	if len(*instructions) == 0 && len(*line) != 0 {
		return false
	}

	len := len(*instructions)
	inst := 0

	for _, color := range *line {
		if color == '?' {
			inst++
			continue
		}
		if byte(color) != (*instructions)[inst%len] {
			return false
		}
		inst++
	}

	return true
}

func partTwo(input string) {
	line := strings.ReplaceAll(input, "\n", "")

	width := 1 // starting the guessed width at 1

	for {
		col := 0
		for ; col < width; col++ {
			seen := make(map[byte]struct{})

			for i := col; i < len(line); i += width {
				if line[i] == '?' {
					continue
				}
				seen[line[i]] = struct{}{}

				// meaning we have multiple different colors required in this column, which is impossible for 1 instruction (within the currently selected `width`) to accomplish
				if len(seen) > 1 {
					break
				}
			}

			if len(seen) > 1 {
				break
			}
		}

		// checking if we satisfied the conditions in all the columns for this width
		if col == width {
			break
		}

		width++
	}

	println(width)
}
