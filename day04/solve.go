package main

import "strings"

const unknown = '?'

func part1(input string) int {
	total := 0
	for barcode := range strings.Lines(input) {
		total += instructionsPerBarcode(strings.TrimSpace(barcode))
	}

	return total
}

func part2(input string) int {
	barcode := strings.ReplaceAll(input, "\n", "")
	return instructionsPerBarcode(strings.TrimSpace(barcode))
}

func instructionsPerBarcode(barcode string) int {
	for step := 1; step < len(barcode); step++ {
		found := true
		for i := 0; i < len(barcode); i++ {
			if !isStepOkForIndex(step, i, barcode) {
				found = false
				break
			}
		}
		if found {
			return step
		}
	}

	return len(barcode)
}

func isStepOkForIndex(step int, index int, input string) bool {
	c := input[index]
	for i := index + step; i < len(input); i += step {
		if unknown != c && unknown != input[i] && c != input[i] {
			return false
		}
		if input[i] != unknown {
			c = input[i]
		}
	}

	c = input[index]
	for i := index - step; i >= 0; i -= step {
		if unknown != c && unknown != input[i] && c != input[i] {
			return false
		}
		if input[i] != unknown {
			c = input[i]
		}
	}

	return true
}
