package aoc2026

import (
	"cmp"
	"slices"
	"strings"
)

type Day2 struct {}

func init() {
	Solvers["2"] = &Day2{}
}

func (d *Day2) GetDistances() map[rune]map[rune]int {
	const LETTERS = "roygbv"
	distances := make(map[rune]map[rune]int)
	for i1, c1 := range LETTERS {
		distances[c1] = make(map[rune]int)
		for i2, c2 := range LETTERS {
			distance := i2 - i1
			if distance <= 0 {
				distance += len(LETTERS)
			}
			distances[c1][c2] = distance
		}
	}
	return distances
}

func (d *Day2) GetDistance(steps string) int {
	current := 'r'
	distances := d.GetDistances()
	distance := 0
	for _, c := range steps {
		distance += distances[current][c]
		current = c
	}
	return distance
}

func (d *Day2) Solve1(data string) int {
	return d.GetDistance(data)
}


func (d *Day2) Solve2(data string) int {
	const ORDER = "rvbgyo"
	letters := []rune(data)
	slices.SortFunc(letters, func(a, b rune) int {
		return cmp.Compare(strings.IndexRune(ORDER, a), strings.IndexRune(ORDER, b))
	})

	return d.GetDistance(string(letters))
}
