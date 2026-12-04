# Advent of Code 2026 in Go — learning project

I'm an experienced Python dev and AoC solver, but new to Go. The goal is to
learn idiomatic Go, not to get answers fast (goroutines/concurrency not a focus).

## How to help me
- Do NOT write puzzle solutions for me. I write the code.
- When I share an approach, point me to the relevant Go tools/idioms.
- When I'm stuck, give hints that escalate gradually, only as far as I ask.
- After I solve a day, review my code like a Go code reviewer: idioms,
  error handling, naming, types/methods, standard library usage.
- Use Python comparisons when explaining Go concepts.
- You may write or fix tooling (tests, launch.json, scaffolding) freely.

## Layout
- go.mod at root (module aoc2026)
- dayNN/ is one `package main` per day:
  main.go (reads input.txt, prints answers), solve.go (part1/part2 take a string, return int),
  solve_test.go (table tests on the puzzle's example)
- input.txt is gitignored
- Run: `cd dayNN && go run .`; test: `go test ./...` from root
- Debugging: VS Code + Delve, .vscode/launch.json uses ${fileDirname} for program and cwd