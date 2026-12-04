package main

import "testing"

func assertWaypointDistance(t *testing.T, start rune, end rune, expected int) {
	d := waypointDistance(start, end)
	if d != expected {
		t.Errorf("Waypoint distance of %c to %c should be %d, got %d", start, end, expected, d)
	}
}

func assertTotalDistance(t *testing.T, program string, expected int) {
	d := totalDistance(program)
	if d != expected {
		t.Errorf("Total distance of %s should be %d, got %d", program, expected, d)
	}
}

func assertLongestDistance(t *testing.T, program string, expected int) {
	d := longestDistance(program)
	if d != expected {
		t.Errorf("Total distance of %s should be %d, got %d", program, expected, d)
	}
}

func TestWaypointDistance(t *testing.T) {
	// Standard distances
	assertWaypointDistance(t, 'r', 'o', 1)
	assertWaypointDistance(t, 'r', 'y', 2)
	assertWaypointDistance(t, 'r', 'g', 3)
	assertWaypointDistance(t, 'r', 'b', 4)
	assertWaypointDistance(t, 'r', 'v', 5)
	assertWaypointDistance(t, 'r', 'r', 6)

	// Start somewhere other than r
	assertWaypointDistance(t, 'o', 'g', 2)

	// Start at the "end"
	assertWaypointDistance(t, 'v', 'r', 1)

	// Wrap
	assertWaypointDistance(t, 'b', 'o', 3)
}

func TestTotalDistance(t *testing.T) {
	assertTotalDistance(t, "obbvb", 16)
	assertTotalDistance(t, "roygbv", 11)
	assertTotalDistance(t, "vbgyor", 30)
	assertTotalDistance(t, "vvvvvv", 35)
}

func TestLongestDistance(t *testing.T) {
	//assertLongestDistance(t, "vrvbvg", 33)
	assertLongestDistance(t, "groovyyoyo", 55)
	assertLongestDistance(t, "roygbvroygbvroygbv", 103)
}
