package main

import (
	"fmt"
	"testing"
)

func TestPart1(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{`#...#
.....
.....
.....
#...#`, 1},
		{`.#..#
.....
.....
.#..#
.....`, 1},
		{`.....
.....
.##..
.##..
.....`, 1},
		{`#.###
.##.#
##.##
.#.#.
.##.#`, 1},
		{`#..#
.##.
.##.
#..#`, 2},
		{`#...#
.....
..#.#
.....
#.#.#`, 2},
		{`.##..
.##.#
.....
#.##.
..##.`, 2},
		{`#.#.#
.....
#.#.#
.....
#.#.#`, 5},
		{`#####
#####
#####
#####
#####`, 30},
	}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("Grid #%d", i), func(t *testing.T) {
			if got := part1(tt.input); got != tt.want {
				t.Errorf("part1(%q) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{`#...#
.....
.....
.....
#...#`, 1},
		{`.#...
....#
.....
#....
...#.`, 1},
		{`#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`, 6},
		{`..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`, 6},
		{`#.###
.##.#
##.##
.#.#.
.##.#`, 5},
		{`#######
#######
#######
#######
#######
#######
#######`, 196},
	}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("Grid #%d", i), func(t *testing.T) {
			if got := part2(tt.input); got != tt.want {
				t.Errorf("part2(%q) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}
