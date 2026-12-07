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
	for i := range forrest {
		for j := range forrest[i] {
			for size := 1; size < len(forrest); size++ {
				if isSquare(forrest, i, j, size) {
					total++
				}
			}
		}
	}
	return total
}

func isSquare(forrest [][]bool, i, j, size int) bool {
	if (i+size) >= len(forrest) || (j+size) >= len(forrest) {
		return false
	}
	if !forrest[i][j] || !forrest[i+size][j] || !forrest[i+size][j+size] || !forrest[i][j+size] {
		return false
	}
	return true
}
