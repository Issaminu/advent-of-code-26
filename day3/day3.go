package main

import (
	"advent26"
	"cmp"
	"slices"
	"strings"
)

type pair = advent26.Pair[int, int]

func main() {
	input := advent26.ReadInputOfDay(3)
	partOne(input)
	partTwo(input)
}

func partOne(input string) {
	lines := strings.Split(input, "\n")

	grid := make([][]rune, len(lines))

	for i, line := range lines {
		grid[i] = []rune(line)
	}

	result := 0

	for i := range grid {
		for j := range grid[i] {
			// checking for top left
			if grid[i][j] != '#' {
				continue
			}

			for jj := j + 1; jj < len(grid[i]); jj++ {
				// checking for top right
				if grid[i][jj] != '#' {
					continue
				}

				// determining the length of the square side
				distance := jj - j

				// checking for bottom left
				if advent26.SafeGetElement(grid, i+distance, j, '.') != '#' {
					continue
				}

				// checking for bottom right
				if advent26.SafeGetElement(grid, i+distance, jj, '.') != '#' {
					continue
				}

				result++

			}
		}
	}

	println(result)

}

func partTwo(input string) {
	lines := strings.Split(input, "\n")

	grid := make([][]rune, len(lines))

	for i, line := range lines {
		grid[i] = []rune(line)
	}

	result := 0

	seen := make(map[[4]pair]struct{})

	for i := range grid {
		for j := range grid[i] {
			// checking for corner 1

			if grid[i][j] != '#' {
				continue
			}

			for ii := i; ii < len(grid); ii++ {
				for jj := j; jj < len(grid[ii]); jj++ {
					if ii == i && jj == j {
						continue
					}

					// checking for corner 2

					if grid[ii][jj] != '#' {
						continue
					}

					// determining the square edge deltas
					distance1 := ii - i
					distance2 := jj - j

					// checking for corner 3

					bottomLeftI := i + distance2
					bottomLeftJ := j - distance1

					if advent26.SafeGetElement(grid, bottomLeftI, bottomLeftJ, '.') != '#' {
						continue
					}

					// checking for corner 4

					bottomRightI := bottomLeftI + distance1
					bottomRightJ := bottomLeftJ + distance2

					if advent26.SafeGetElement(grid, bottomRightI, bottomRightJ, '.') != '#' {
						continue
					}

					coords := [4]pair{{First: i, Second: j}, {First: ii, Second: jj}, {First: bottomLeftI, Second: bottomLeftJ}, {First: bottomRightI, Second: bottomRightJ}}

					sortCoords(&coords)

					// checking if we seen this square before using it's 4 coords
					if _, ok := seen[coords]; ok {
						continue
					}
					seen[coords] = struct{}{}

					result++

				}
			}
		}
	}

	println(result)

}

func sortCoords(coords *[4]pair) {
	slices.SortFunc(coords[:], func(a pair, b pair) int {
		if a.First != b.First {
			return cmp.Compare(a.First, b.First)
		}
		return cmp.Compare(a.Second, b.Second)
	})
}
