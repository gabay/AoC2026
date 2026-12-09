package aoc2026

import "fmt"

type Solver interface {
	Solve1(data string) int
	Solve2(data string) int
}

var Solvers = map[string]Solver{}

func GetSolver(day string) (Solver, error) {
	if solver, ok := Solvers[day]; ok {
		return solver, nil
	}

	return nil, fmt.Errorf("no solver for day %d", day)
}

func PanicOnErr(err error) {
	if (err != nil) {
		panic(err)
	}
}

type Point struct {
	x int
	y int
}