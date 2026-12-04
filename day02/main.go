package main

import (
	_ "embed"
	"fmt"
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
	fmt.Println(totalDistance(input))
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
