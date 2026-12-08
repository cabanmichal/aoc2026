package main

import (
	"fmt"
	"testing"
)

func TestOct(t *testing.T) {
	tests := []struct {
		input, want int
	}{
		{0, 0},
		{7, 7},
		{8, 10},
		{123, 173},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.input), func(t *testing.T) {
			if got := octButton(tt.input); got != tt.want {
				t.Errorf("octButton(%d) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}

func TestSwap(t *testing.T) {
	tests := []struct {
		name              string
		a, b, input, want int
	}{
		{"zero", 0, 8, 0, 8},
		{"1 digit", 1, 2, 1, 2},
		{"no swap", 0, 1, 123, 123},
		{"all swap", 1, 2, 11, 22},
		{"margin swap", 5, 8, 5435, 8438},
		{"middle swap", 3, 6, 12345, 12645},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := swapButton(tt.a, tt.b)
			if got := f(tt.input); got != tt.want {
				t.Errorf("swapButton(%d, %d)(%d) = %d, want %d", tt.a, tt.b, tt.input, got, tt.want)
			}
		})
	}
}

func TestPart1(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{"[9] [*9] [/2] [1->9] [oct] [bksp]", 4268},
	}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("Test#%d:", i), func(t *testing.T) {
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
		{"[9] [*9] [/2] [1->9] [oct] [bksp]", 35332647},
	}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("Test#%d:", i), func(t *testing.T) {
			if got := part2(tt.input); got != tt.want {
				t.Errorf("part2(%q) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}
