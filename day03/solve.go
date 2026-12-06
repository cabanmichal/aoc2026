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

func (g grid) size() int {
	return g.rows() * g.columns()
}

func part1(input string) int {
	g := toGrid(input)
	total := 0
	for r, row := range g {
		trees := treesInRow(r, row)
		for i := 0; i < len(trees)-1; i++ {
			for j := i + 1; j < len(trees); j++ {
				if allValid(g, squareLoactions(trees[i], trees[j])) {
					total++
				}
			}
		}
	}

	return total
}

func part2(input string) int {
	g := toGrid(input)
	all := findAllTrees(g)
	total := 0
	for _, t := range all {
		for _, r := range findRightTrees(all, t) {
			if areSquareCorners(g, t, r) {
				total++
			}
		}
	}
	return total
}

func toGrid(input string) grid {
	grid := make(grid, 0)
	for line := range strings.Lines(input) {
		grid = append(grid, []byte(strings.TrimSpace(line)))
	}

	return grid
}

func treesInRow(r int, row []byte) []location {
	locations := make([]location, 0)
	for c, v := range row {
		if v == tree {
			locations = append(locations, location{r, c})
		}
	}

	return locations
}

func squareLoactions(tl location, tr location) []location {
	corners := make([]location, 4)
	d := tr.col - tl.col
	corners[0] = tl
	corners[1] = tr
	corners[2] = location{tl.row + d, tl.col}
	corners[3] = location{tr.row + d, tr.col}

	return corners
}

func allValid(g grid, trees []location) bool {
	for _, loc := range trees {
		if loc.col >= g.columns() || loc.row >= g.rows() {
			return false
		}
		if g[loc.row][loc.col] != tree {
			return false
		}
	}

	return true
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

func findRightTrees(trees []location, t location) []location {
	filtered := make([]location, 0)
	for _, loc := range trees {
		if loc.col >= t.col && loc.row > t.row {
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
