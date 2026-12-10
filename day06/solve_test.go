package main

import "testing"

func TestPart1(t *testing.T) {
	tests := []struct {
		name, input string
		want        int
	}{
		{"example",
			`7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`,
			6},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part1(tt.input); got != tt.want {
				t.Errorf("part1(%q) = %d, want: %d", tt.input, got, tt.want)
			}
		})
	}
}
