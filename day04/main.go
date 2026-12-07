package main

import (
	"fmt"
	"os"
)

func main() {
	path := "input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	input := string(data)
	fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(input))
}
