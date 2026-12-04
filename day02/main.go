package main

import (
	_ "embed"
	"fmt"
	"slices"
	"strings"
)

//go:embed input.txt
var input string

const StartingWaypoint = 'r'
const WAYPOINTS = "roygbv"

func main() {
	fmt.Println(totalDistance(input))
	fmt.Println(longestDistance(input))
}

func totalDistance(program string) int {
	distance := 0

	currentWaypoint := StartingWaypoint
	for _, c := range program {
		distance += waypointDistance(currentWaypoint, c)
		currentWaypoint = c
	}

	return distance
}

func waypointDistance(start rune, end rune) int {
	startI := strings.IndexRune(WAYPOINTS, start)
	endI := strings.IndexRune(WAYPOINTS, end)

	n := len(WAYPOINTS)
	if start == end {
		return n
	}
	return (endI - startI + n) % n
}

func longestDistance(program string) int {
	chars := []rune(program)
	slices.SortFunc(chars, func(a rune, b rune) int {
		aI := strings.IndexRune(WAYPOINTS, a)
		bI := strings.IndexRune(WAYPOINTS, b)

		if a == b {
			return 0
		}
		if a == 'r' {
			return -1
		}
		if b == 'r' {
			return 1
		}

		if aI < bI {
			return 1
		}
		if aI > bI {
			return -1
		}
		return 0
	})

	return totalDistance(string(chars))
}
