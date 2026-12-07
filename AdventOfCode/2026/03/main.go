package main

import (
	"fmt"
	"os"
	"strings"
)

const (
	dirt = '.'
	tree = '#'
)

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	forrest := loadForrest(string(data))
	count := countSquares(forrest)

	fmt.Printf("Forrest contains %d squares\n", count)
}

func loadForrest(data string) [][]bool {
	lines := strings.Split(data, "\n")
	size := len(lines[0])
	forrest := make([][]bool, size)
	for i, line := range lines {
		for j, ch := range line {
			if j == 0 {
				forrest[i] = make([]bool, size)
			}
			isTree := (ch == tree)
			forrest[i][j] = isTree
		}
	}
	return forrest
}

func countSquares(forrest [][]bool) int {
	total := 0
	// Start at the topmost corner, choosing the left one if two share a row.
	for i := range forrest {
		for j, hasTree := range forrest[i] {
			if !hasTree {
				continue
			}
			for size := 1; i+size < len(forrest); size++ {
				for rotation := 0; rotation <= j && i+size+rotation < len(forrest); rotation++ {
					if isSquare(forrest, i, j, size, rotation) {
						total++
					}
				}
			}
		}
	}
	return total
}

func isSquare(forrest [][]bool, row, col, size, rotation int) bool {
	if size <= 0 || rotation < 0 {
		return false
	}

	// Rotating the first side (down, right) by 90 degrees gives (right, -down).
	corners := [4][2]int{
		{row, col},
		{row + rotation, col + size},
		{row + size, col - rotation},
		{row + rotation + size, col + size - rotation},
	}
	for _, corner := range corners {
		r, c := corner[0], corner[1]
		if r < 0 || r >= len(forrest) || c < 0 || c >= len(forrest[r]) || !forrest[r][c] {
			return false
		}
	}
	return true
}
