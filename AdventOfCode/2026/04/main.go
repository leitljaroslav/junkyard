package main

import (
	"fmt"
	"os"
	"strings"
)

const (
	colors    = "roygbv"
	illegible = '?'
)

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	total := totalInstructionCount(string(data))
	fmt.Printf("Total instruction count is %d\n", total)

	joined := strings.ReplaceAll(string(data), "\n", "")
	fmt.Printf("Joined barcode instruction count is %d\n", minInstructionCount(joined))
}

// minInstructionCount returns the fewest instructions the printer needs to
// reproduce the barcode. Illegible colors (?) match any color.
// It panics on any character outside "roygbv?".
func minInstructionCount(barcode string) int {
	for _, c := range barcode {
		if c != illegible && !strings.ContainsRune(colors, c) {
			panic(fmt.Sprintf("invalid color %q in barcode %q", c, barcode))
		}
	}

	for count := 1; count < len(barcode); count++ {
		if canPrint(barcode, count) {
			return count
		}
	}
	// Instructions equal to the barcode itself always reproduce it.
	return len(barcode)
}

// canPrint reports whether some instructions of the given count reproduce
// the barcode. Instruction i%count prints barcode position i, so all known
// colors that share an instruction must be the same color.
func canPrint(barcode string, count int) bool {
	instructions := make([]byte, count)
	for i := range len(barcode) {
		color := barcode[i]
		if color == illegible {
			continue
		}
		j := i % count
		if instructions[j] == 0 {
			instructions[j] = color
		} else if instructions[j] != color {
			return false
		}
	}
	return true
}

// totalInstructionCount sums minInstructionCount over every barcode in data,
// one barcode per line. Blank lines are skipped.
func totalInstructionCount(data string) int {
	total := 0
	for line := range strings.Lines(data) {
		barcode := strings.TrimSpace(line)
		if barcode == "" {
			continue
		}
		total += minInstructionCount(barcode)
	}
	return total
}
