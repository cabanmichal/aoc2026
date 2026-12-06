package main

import (
	"strings"
)

const tree = '#'

type location struct {
	row, col int
}

func (p location) add(dr, dc int) location {
	return location{p.row + dr, p.col + dc}
}

type grid [][]byte

func (g grid) rows() int {
	return len(g)
}

func (g grid) columns() int {
	return len(g[0])
}

func (g grid) inBounds(p location) bool {
	return p.row >= 0 && p.row < g.rows() && p.col >= 0 && p.col < g.columns()
}

func (g grid) isTree(p location) bool {
	return g.inBounds(p) && g[p.row][p.col] == tree
}

func (g grid) trees() []location {
	var list []location
	for r, row := range g {
		for c, v := range row {
			if v == tree {
				list = append(list, location{r, c})
			}
		}
	}

	return list
}

func (g grid) areSquareCorners(top, right location) bool {
	dc := right.col - top.col
	dr := right.row - top.row
	bottom := right.add(dc, -dr)
	left := bottom.add(-dr, -dc)

	return g.isTree(bottom) && g.isTree(left)
}

func part1(input string) int {
	return countSquares(input, func(a, b location) bool { return a.row == b.row && a.col < b.col })
}

func part2(input string) int {
	return countSquares(input, func(a, b location) bool { return a.row <= b.row && a.col < b.col })
}

func toGrid(input string) grid {
	var g grid
	for line := range strings.Lines(input) {
		g = append(g, []byte(strings.TrimSpace(line)))
	}

	return g
}

func countSquares(input string, isCandidate func(top, right location) bool) int {
	g := toGrid(input)
	trees := g.trees()
	total := 0
	for _, top := range trees {
		for _, right := range trees {
			if isCandidate(top, right) && g.areSquareCorners(top, right) {
				total++
			}
		}
	}

	return total
}
