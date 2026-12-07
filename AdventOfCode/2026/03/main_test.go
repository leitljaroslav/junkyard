package main

import (
	"reflect"
	"testing"
)

func TestLoadForrest(t *testing.T) {
	input := `#...#
.....
.....
.....
#...#`
	want := [][]bool{
		{true, false, false, false, true},
		{false, false, false, false, false},
		{false, false, false, false, false},
		{false, false, false, false, false},
		{true, false, false, false, true},
	}

	if got := loadForrest(input); !reflect.DeepEqual(got, want) {
		t.Errorf("loadForrest() = %v, want %v", got, want)
	}
}

func TestCountSquares(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name: "outer corners",
			input: `#...#
.....
.....
.....
#...#`,
			want: 1,
		},
		{
			name: "offset corners",
			input: `.#..#
.....
.....
.#..#
.....`,
			want: 1,
		},
		{
			name: "nested squares",
			input: `#..#
.##.
.##.
#..#`,
			want: 2,
		},
		{
			name: "spaced trees",
			input: `#.#.#
.....
#.#.#
.....
#.#.#`,
			want: 5,
		},
		{
			name: "all trees",
			input: `#####
#####
#####
#####
#####`,
			want: 30,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := countSquares(loadForrest(tt.input))
			if got != tt.want {
				t.Errorf("countSquares() = %d, want %d", got, tt.want)
			}
		})
	}
}
