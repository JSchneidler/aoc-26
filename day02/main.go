package main

import (
	_ "embed"
	"fmt"
	"slices"
)

//go:embed input.txt
var input string

const StartingWaypoint = 'r'

var WAYPOINTS = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func main() {
	//fmt.Println(totalDistance(input))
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
	if start == end {
		return len(WAYPOINTS)
	} else if WAYPOINTS[start] < WAYPOINTS[end] {
		return WAYPOINTS[end] - WAYPOINTS[start]
	} else {
		return len(WAYPOINTS) - WAYPOINTS[start] + WAYPOINTS[end]
	}
}

func longestDistance(program string) int {
	chars := []rune(program)
	slices.SortFunc(chars, func(a rune, b rune) int {
		if a == 'r' {
			return -1
		}
		if b == 'r' {
			return 1
		}

		if WAYPOINTS[a] < WAYPOINTS[b] {
			return 1
		}
		if WAYPOINTS[a] > WAYPOINTS[b] {
			return -1
		}
		return 0
	})

	return totalDistance(string(chars))
}
