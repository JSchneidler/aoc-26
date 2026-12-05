package main

import (
	_ "embed"
	"fmt"
	"math"
	"strings"
)

//go:embed input.txt
var input string

func main() {
	fmt.Println(countSquares(input))
}

func countSquares(forestStr string) int {
	forest := make2DArray(forestStr)
	forestDimension := len(forest)

	sum := 0
	for r := 0; r < forestDimension-1; r++ { // Squares can't start on last row
		for c := 0; c < forestDimension-1; c++ { // Squares can't start on last column
			if forest[r][c] == '#' {
				//fmt.Printf("Square candidate: (%d, %d)\n", r, c)
				for c2 := c + 1; c2 < forestDimension; c2++ {
					if forest[r][c2] == '#' {
						//fmt.Printf("Square candidate (top edge: (%d, %d)\n", r, c2)
						rowBottom := r + c2 - c
						if rowBottom < forestDimension {
							if forest[rowBottom][c] == '#' && forest[rowBottom][c2] == '#' {
								//fmt.Printf("Square found! (%d)", sum)
								sum += 1
							}
						}
					}
				}
			}
		}
	}

	return sum
}

func make2DArray(forestStr string) [][]rune {
	dimension := int(math.Sqrt(float64(len(forestStr))))

	lines := strings.Split(forestStr, "\n")
	forest := make([][]rune, dimension)
	for i := range dimension {
		forest[i] = make([]rune, dimension)
		forest[i] = []rune(lines[i])
	}

	return forest
}
