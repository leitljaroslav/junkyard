package main

import (
	"fmt"
	"os"
)

func main() {
	sharedWaypoints := "roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv"
	data, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	dist := CalculateDistance(data, sharedWaypoints)
	fmt.Printf("Total distance is %d\n", dist)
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

func RearrangeProgram(program []byte, waypoints string) ([]byte, int) {
	return program, -1
}
