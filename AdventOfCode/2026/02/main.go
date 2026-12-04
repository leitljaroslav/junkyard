package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

func main() {
	sharedWaypoints := "roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv"
	data, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	dist := CalculateDistance(data, sharedWaypoints)
	fmt.Printf("Total distance is %d\n", dist)

	_, dist = RearrangeProgram(data, sharedWaypoints)
	fmt.Printf("Rearranged distance is %d\n", dist)
}

func CalculateDistance(program []byte, waypoints string) int {
	fmt.Printf("Program: %q\nWaypoints: %q\n", program, waypoints)
	total := 0
	pos := 0
	for _, b := range program {
		dist := DistanceToNextWaypoint(b, pos, waypoints)
		if dist == -1 {
			panic("Distance to next waypoint is -1")
		}

		pos += dist
		// wrap around the position around waypoints
		if pos >= len(waypoints) {
			pos -= len(waypoints)
		}
		total += dist
	}
	return total
}

func DistanceToNextWaypoint(waypoint byte, position int, waypoints string) int {
	distance := 0
	offset := 1
	for {
		if position+offset >= len(waypoints) {
			offset = position * -1
		}
		r := waypoints[position+offset]
		distance++
		offset++

		if r == waypoint {
			return distance
		}
		if distance > len(waypoints) {
			return -1
		}
	}
}

// RearrangeProgram reorders the program to make the robot travel the longest distance.
// The robot starts on waypoints[0], so it first visits that waypoint again (a full lap),
// then moves backwards through the waypoint cycle, each step being almost a full lap.
func RearrangeProgram(program []byte, waypoints string) ([]byte, int) {
	rank := func(b byte) int {
		i := strings.IndexByte(waypoints, b)
		if i == 0 {
			return len(waypoints)
		}
		return i
	}

	rearranged := slices.Clone(program)
	slices.SortFunc(rearranged, func(a, b byte) int {
		return rank(b) - rank(a)
	})
	return rearranged, CalculateDistance(rearranged, waypoints)
}
