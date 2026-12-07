package main

import (
	"fmt"
	"testing"
)

func TestPart1(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{},
	}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("Test #%d:", i), func(*testing.T) {
			if got := part2(tt.input); got != tt.want {
				t.Errorf("part2(%q) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}
