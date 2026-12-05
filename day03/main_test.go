package main

import (
	"strings"
	"testing"
)

func assertSquareCount(t *testing.T, forest string, expected int) {
	c := countSquares(strings.Trim(forest, "\n"))
	if c != expected {
		t.Errorf("Expected tree count: %d, got %d", expected, c)
	}
}

func TestCountSquares1(t *testing.T) {
	forest :=
		`
#...#
.....
.....
.....
#...#
`
	assertSquareCount(t, forest, 1)

	forest = `
.#..#
.....
.....
.#..#
.....
`
	assertSquareCount(t, forest, 1)

	forest = `
.....
.....
.##..
.##..
.....
`
	assertSquareCount(t, forest, 1)

	forest = `
#.###
.##.#
##.##
.#.#.
.##.#
`
	assertSquareCount(t, forest, 1)
}

func TestCountSquares2(t *testing.T) {
	forest := `
#..#
.##.
.##.
#..#
`
	assertSquareCount(t, forest, 2)

	forest = `
#...#
.....
..#.#
.....
#.#.#
`
	assertSquareCount(t, forest, 2)

	forest = `
#...#..
.......
..#...#
.......
#...#..
.......
..#...#
`
	assertSquareCount(t, forest, 2)

	forest = `
.##..
.##.#
.....
#.##.
..##.
`
	assertSquareCount(t, forest, 2)
}

func TestCountSquaresLarge(t *testing.T) {
	forest := `
#.#.#
.....
#.#.#
.....
#.#.#
`
	assertSquareCount(t, forest, 5)

	forest = `
#####
#####
#####
#####
#####
`
	assertSquareCount(t, forest, 30)
}
