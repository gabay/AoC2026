package aoc2026

import (
	"strings"
)

type Day3 struct {}

func init() {
	Solvers["3"] = &Day3{}
}

func (d *Day3) ParseInput(data string) [][]bool {
	lines := strings.Split(data, "\n")
	result := make([][]bool, len(lines))
	for i, line := range lines {
		result[i] = make([]bool, len(line))
		for j, char := range line {
			result[i][j] = (char == '#')
		}
	}
	return result
}

func (d *Day3) CountSquares(input [][]bool) int {
	squares := 0
	for i1, row := range input {
		for j1, cell1 := range row {
			if !cell1 {
				continue
			}

			for d := 1; d <= len(input); d++ {
				i2 := i1 + d
				j2 := j1 + d

				if i2 >= len(input) || j2 >= len(row) {
					continue
				}

				if cell1 && input[i1][j2] && input[i2][j1] && input[i2][j2] {
					squares++
				}
			}
		}
	}

	return squares
}

func (d *Day3) Solve1(data string) int {
	input := d.ParseInput(data)
	return d.CountSquares(input)
}


func (d *Day3) CountSquaresWithRotations(input [][]bool) int {
	squares := d.CountSquares(input)

	I := len(input)
	J := len(input[0])

	for i1, row := range input {
		for j1, cell1 := range row {
			if !cell1 {
				continue
			}

			for di := 1; di < len(input); di++ {
				for dj := 1; dj <= len(row); dj++ {
					i2 := i1 + di
					j2 := j1 + dj

					i3 := i1 + dj
					j3 := j1 - di

					i4 := i3 + di
					j4 := j3 + dj

					if i2 < 0 || j2 < 0 || i3 < 0 || j3 < 0 || i4 < 0 || j4 < 0 {
						continue
					}

					if i2 >= I || j2 >= J || i3 >= I || j3 >= J || i4 >= I || j4 >= J {
						continue
					}

					if input[i2][j2] && input[i3][j3] && input[i4][j4] {
						squares++
					}
				}
			}
		}
	}

	return squares
}

func (d *Day3) Solve2(data string) int {
	input := d.ParseInput(data)
	return d.CountSquaresWithRotations(input)
}
