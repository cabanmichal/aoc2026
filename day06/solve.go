package main

import (
	"math"
	"strconv"
	"strings"
)

type set map[int]struct{}

func (s set) add(item int) {
	s[item] = struct{}{}
}

func (s set) contains(item int) bool {
	_, ok := s[item]
	return ok
}

type graph map[int]set

func (g graph) contains(item int) bool {
	_, ok := g[item]
	return ok
}

func (g graph) addEdge(a, b int) {
	if !g.contains(a) {
		g[a] = make(set)
	}
	g[a].add(b)
}

func (g graph) traverse(start int, limit int) (distance int) {
	seen := make(set)
	seen.add(start)
	current := make(set)
	current.add(start)

	for len(current) > 0 {
		next := make(set)
		for node := range current {
			for adj := range g[node] {
				if !seen.contains(adj) {
					next.add(adj)
					seen.add(adj)
				}
			}
		}
		current = next
		distance++

		if distance > limit {
			return distance
		}
	}

	return distance
}

func (g graph) findCenter() int {
	minDistance := math.MaxInt
	var center int
	for node := range g {
		distance := g.traverse(node, minDistance)

		if distance < minDistance {
			minDistance = distance
			center = node
		}
	}

	return center
}

func makeGraph(input string) graph {
	g := make(graph)
	for line := range strings.FieldsSeq(input) {
		left, right, _ := strings.Cut(line, "-")
		node, _ := strconv.Atoi(left)

		for neighbour := range strings.SplitSeq(right, ",") {
			n, _ := strconv.Atoi(neighbour)
			g.addEdge(node, n)
			g.addEdge(n, node)
		}
	}

	return g
}

func part1(input string) int {
	g := makeGraph(input)
	return g.findCenter()
}

func part2(input string) int {
	return 0
}
