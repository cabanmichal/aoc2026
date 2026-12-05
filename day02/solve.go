package main

import (
	"strings"
)

const colors = "roygbv"

func part1(input string) int {
	return distance(input)
}

func part2(input string) int {
	counter := make(map[rune]int)
	for _, r := range input {
		counter[r]++
	}

	var sb strings.Builder
	for i := range len(colors) {
		c := rune(colors[(len(colors)-i)%len(colors)])
		n, _ := counter[c]
		sb.WriteString(strings.Repeat(string(c), n))
	}

	return distance(sb.String())
}

func distance(program string) int {
	total := 0
	current := rune(colors[0])
	// distances := distanceMap()
	for _, step := range program {
		d := strings.IndexRune(colors, step) - strings.IndexRune(colors, current)
		if d <= 0 {
			d += len(colors)
		}
		current = step
		total += d
	}

	return total
}

func distanceMap() map[rune]int {
	m := make(map[rune]int, len(colors))
	for i, r := range colors {
		m[r] = i
	}

	return m
}
