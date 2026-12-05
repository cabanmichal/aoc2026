package main

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
)

type countPair struct {
	value int
	count int
}

func part1(input string) int {
	return solve(input, func(a, b countPair) int { return cmp.Compare(b.count, a.count) })
}

func part2(input string) int {
	return solve(input, func(a, b countPair) int { return cmp.Compare(a.count, b.count) })
}

func countValues(input string) []countPair {
	counter := make(map[int]int)
	for line := range strings.Lines(input) {
		n, err := strconv.Atoi(strings.Fields(line)[0])
		if err != nil {
			panic(err)
		}
		counter[n]++
	}

	counts := make([]countPair, 0, len(counter))
	for k, v := range counter {
		counts = append(counts, countPair{k, v})
	}

	return counts
}

func solve(input string, order func(a, b countPair) int) int {
	counts := countValues(input)
	slices.SortFunc(counts, order)
	result := 1
	for _, c := range counts[:3] {
		result *= c.value
	}

	return result
}
