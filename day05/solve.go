package main

import (
	"slices"
	"strconv"
	"strings"
)

type button func(value int) int

func part1(input string) int {
	numbers := make(map[int]bool)
	perms := sequences(parseInput(input), 3)
	for _, p := range perms {
		numbers[pressButtons(p)] = true
	}

	total := 0
	for n := range numbers {
		total += n
	}

	return total
}

func part2(input string) int {

	return 0
}

func sequences(buttons []button, maxLen int) [][]button {
	var result [][]button
	var stack [][]button

	for _, b := range buttons {
		stack = append(stack, []button{b})
	}

	for len(stack) > 0 {
		n := len(stack) - 1
		top := stack[n]
		result = append(result, top)
		stack = stack[:n]

		if len(top) < maxLen {
			for _, b := range buttons {
				clone := slices.Clone(top)
				clone = append(clone, b)
				stack = append(stack, clone)
			}
		}
	}

	return result
}

func appendButton(n int) button {
	return func(value int) int {
		return value*10 + n
	}
}

func multiplyButton(n int) button {
	return func(value int) int {
		return value * n
	}
}

func divideButton(n int) button {
	return func(value int) int {
		return value / n
	}
}

func swapButton(a, b int) button {
	return func(value int) int {
		if value == 0 && a == 0 {
			return b
		}

		swapped := 0
		m := 1
		for value > 0 {
			d := value % 10
			if d == a {
				d = b
			}
			swapped += d * m
			value /= 10
			m *= 10
		}

		return swapped
	}
}

func octButton(n int) int {
	oct := 0
	m := 1

	for n > 0 {
		oct += (n % 8) * m
		n /= 8
		m *= 10
	}

	return oct
}

func bkspButton(n int) int {
	return n / 10
}

func parseInput(input string) []button {
	var buttons []button
	for field := range strings.FieldsSeq(input) {
		buttons = append(buttons, parseButton(field))
	}

	return buttons
}

func parseButton(input string) button {
	input = strings.Trim(input, "[]")
	if input == "bksp" {
		return bkspButton
	}
	if input == "oct" {
		return octButton
	}
	if strings.Contains(input, "->") {
		a := int(input[0] - '0')
		b := int(input[len(input)-1] - '0')
		return swapButton(a, b)
	}
	if input[0] == '/' {
		n := int(input[1] - '0')
		return divideButton(n)
	}
	if input[0] == '*' {
		n := int(input[1] - '0')
		return multiplyButton(n)
	}

	n, _ := strconv.Atoi(input)
	return appendButton(n)
}

func pressButtons(buttons []button) int {
	result := 0
	for _, b := range buttons {
		result = b(result)
	}

	return result
}
