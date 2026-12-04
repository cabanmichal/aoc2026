package main

import (
	"strconv"
	"strings"
)

func part1(input string) int {
	counts := makeCounter(input)
	result := 0
	for i := 0; i < 3; i++ {
		max := 0
		imax := 0

		for j := 0; j < len(counts); j++ {
			if counts[j] > max {
				max = counts[j]
				imax = j
			}
		}

		if result == 0 {
			result = imax
		} else {
			result *= imax
		}

		counts[imax] = 0
		max = 0
	}

	return result
}

func part2(input string) int {
	return 0
}

func makeCounter(input string) []int {
	counts := make([]int, 1000)
	for _, line := range strings.Split(strings.TrimSpace(input), "\n") {
		n, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}
		counts[n]++
	}

	return counts
}
