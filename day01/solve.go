package main

import (
	"strconv"
	"strings"
)

func part1(input string) int {
	return solve(input, true)
}

func part2(input string) int {
	return solve(input, false)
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

func solve(input string, mostCommon bool) int {
	counts := makeCounter(input)
	result := 0
	for i := 0; i < 3; i++ {
		var extreme int
		if mostCommon {
			extreme = 0
		} else {
			extreme = len(counts)
		}
		iextreme := 0

		for j := 0; j < len(counts); j++ {
			if counts[j] == 0 {
				continue
			}
			if (mostCommon && counts[j] > extreme) || (!mostCommon && counts[j] < extreme) {
				extreme = counts[j]
				iextreme = j
			}
		}

		if result == 0 {
			result = iextreme
		} else {
			result *= iextreme
		}

		counts[iextreme] = 0
		if mostCommon {
			extreme = 0
		} else {
			extreme = len(counts)
		}
	}

	return result
}
