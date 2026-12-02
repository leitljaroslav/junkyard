package main

import (
	"fmt"
	"testing"
)

func TestCalculateDistance(t *testing.T) {
	sharedWaypoints := "roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv"
	tests := []struct {
		input     string
		waypoints string
		expected  int
	}{
		{input: "roygbv", expected: 11, waypoints: sharedWaypoints},
		{input: "vbgyor", expected: 30, waypoints: sharedWaypoints},
		{input: "vvvvvv", expected: 35, waypoints: sharedWaypoints},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := CalculateDistance([]byte(tt.input), tt.waypoints)
			if got != tt.expected {
				t.Errorf("Test fail! For input %q want '%d', got '%d'", tt.input, tt.expected, got)
			}
		})
	}
}

func TestDistanceToNextWaypoint(t *testing.T) {
	sharedWaypoints := "roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv"
	tests := []struct {
		waypoint  byte
		position  int
		waypoints string
		expected  int
	}{
		{waypoint: []byte("r")[0], position: 0, expected: 6, waypoints: sharedWaypoints},
		{waypoint: []byte("o")[0], position: len(sharedWaypoints) - 2, expected: 3, waypoints: sharedWaypoints},
		{waypoint: []byte("y")[0], position: 31, expected: 1, waypoints: sharedWaypoints},
		{waypoint: []byte("w")[0], position: 0, expected: -1, waypoints: sharedWaypoints},
	}

	for _, tt := range tests {
		name := fmt.Sprintf("Waypoint - %s, pos %d", string(tt.waypoint), tt.position)
		t.Run(name, func(t *testing.T) {
			got := DistanceToNextWaypoint(tt.waypoint, tt.position, sharedWaypoints)
			if got != tt.expected {
				t.Errorf("Test fail! For input %q/%d want '%d', got '%d'", string(tt.waypoint), tt.position, tt.expected, got)
			}
		})
	}
}
