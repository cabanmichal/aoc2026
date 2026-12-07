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
	barcode := strings.Join(strings.Fields(input), "")
	return instructionsPerBarcode(barcode)
}

func instructionsPerBarcode(barcode string) int {
	for period := 1; period < len(barcode); period++ {
		if fitsPeriod(period, barcode) {
			return period
		}
	}

	return len(barcode)
}

func fitsPeriod(period int, barcode string) bool {
	slots := make([]byte, period)
	for i := 0; i < len(barcode); i++ {
		b := barcode[i]
		if b == unknown {
			continue
		}

		slot := i % period
		if v := slots[slot]; v != 0 && v != b {
			return false
		}
		slots[slot] = b
	}

	return true
}
