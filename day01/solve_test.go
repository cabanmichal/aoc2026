package main

import "testing"

const example = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

func TestPart1(t *testing.T) {
	got := part1(example)
	want := 186276
	if got != want {
		t.Errorf("part1(example) = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	got := part2(example)
	want := 193050
	if got != want {
		t.Errorf("part2(example) = %d, want %d", got, want)
	}
}
