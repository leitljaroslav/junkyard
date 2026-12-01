package main

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	occurrences := make(map[int]int)

	data, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	for line := range strings.Lines(string(data)) {
		id, err := strconv.Atoi(strings.TrimSpace(line))
		if err != nil {
			panic(err)
		}
		occurrences[id]++
	}

	// Sort ids by count ascending, id as tie-break for deterministic output.
	ids := slices.SortedFunc(maps.Keys(occurrences), func(a, b int) int {
		return cmp.Or(cmp.Compare(occurrences[a], occurrences[b]), cmp.Compare(a, b))
	})

	most := slices.Clone(ids[len(ids)-3:])
	slices.Reverse(most)

	report("Three most common ids", most, occurrences)
	report("Three least common ids", ids[:3], occurrences)
}

func report(title string, ids []int, counts map[int]int) {
	fmt.Printf("%s:\n", title)
	product := 1
	for _, id := range ids {
		fmt.Printf("\t%d: %d\n", id, counts[id])
		product *= id
	}
	fmt.Printf("--------\nMult result: %d\n", product)
}
