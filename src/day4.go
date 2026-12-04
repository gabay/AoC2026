package aoc2026

import (
	"strings"
)

type Day4 struct {}

func init() {
	Solvers["4"] = &Day4{}
}

func (d *Day4) GetShortestRepresentationLength(line string) int {
	for length := 1; length < len(line); length++ {
		if d.CanRepresentWithLengthN(line, length) {
			return length
		}
	}
	return len(line)
}

func (d *Day4) CanRepresentWithLengthN(line string, length int) bool {
	constraints := make(map[int]rune)
	for i, char := range line {
		if char == '?' {
			continue
		}
		position := i % length

		value, exists := constraints[position]
		if !exists {
			constraints[position] = char
		} else if value != char {
			return false
		}
	}
	return true
}

func (d *Day4) Solve1(data string) int {
	count := 0
	for _, line := range strings.Split(data, "\n") {
		count += d.GetShortestRepresentationLength(line)
	}
	return count
}

func (d *Day4) Solve2(data string) int {
	return d.GetShortestRepresentationLength(strings.ReplaceAll(data, "\n", ""))
}
