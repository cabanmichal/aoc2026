package main

import (
	"strings"
)

const tree = '#'

type location struct {
	row int
	col int
}

type grid [][]byte

func (g grid) rows() int {
	return len(g)
}

func (g grid) columns() int {
	return len(g[0])
}

func part1(input string) int {
	return countSquares(input, findRightCorners1)
}

func part2(input string) int {
	return countSquares(input, findRightCorners2)
}

func toGrid(input string) grid {
	grid := make(grid, 0)
	for line := range strings.Lines(input) {
		grid = append(grid, []byte(strings.TrimSpace(line)))
	}

	return grid
}

func findAllTrees(g grid) []location {
	trees := make([]location, 0)
	for r, row := range g {
		for c, v := range row {
			if v == tree {
				trees = append(trees, location{r, c})
			}
		}
	}

	return trees
}

func findRightCorners1(trees []location, t location) []location {
	filtered := make([]location, 0)
	for _, loc := range trees {
		if loc.row > t.row {
			break
		}
		if loc.col > t.col && loc.row == t.row {
			filtered = append(filtered, loc)
		}
	}

	return filtered
}

func findRightCorners2(trees []location, t location) []location {
	filtered := make([]location, 0)
	for _, loc := range trees {
		if loc.col > t.col && loc.row >= t.row {
			filtered = append(filtered, loc)
		}
	}

	return filtered
}

func isTree(g grid, p location) bool {
	return p.row >= 0 && p.row < g.rows() && p.col >= 0 && p.col < g.columns() && g[p.row][p.col] == tree
}

func areSquareCorners(g grid, top location, right location) bool {
	dc := right.col - top.col
	dr := right.row - top.row
	bottom := location{right.row + dc, right.col - dr}
	left := location{bottom.row - dr, bottom.col - dc}

	return isTree(g, bottom) && isTree(g, left)
}

func countSquares(input string, rightCorners func([]location, location) []location) int {
	g := toGrid(input)
	trees := findAllTrees(g)
	total := 0
	for _, t := range trees {
		for _, r := range rightCorners(trees, t) {
			if areSquareCorners(g, t, r) {
				total++
			}
		}
	}

	return total
}
