package aoc2026

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
)

type Day1 struct {}

func init() {
	Solvers["1"] = &Day1{}
}

func (d *Day1) Parse(data string) (occurances map[int]int, keys []int) {
	lines := strings.Split(data, "\n")
	numbers := []int{}
	for _, line := range lines {
		number, _ := strconv.Atoi(line)
		numbers = append(numbers, number)
	}

	occurances = make(map[int]int)
	for _, number := range numbers {
		occurances[number]++
	}
	keys = []int{}
	for key := range occurances {
		keys = append(keys, key)
	}
	return occurances, keys
}

func (d *Day1) Solve1(data string) int {
	occurances, keys := d.Parse(data)

	slices.SortFunc(keys, func(i, j int) int {
		return -cmp.Compare(occurances[i], occurances[j])
	})
	return keys[0] * keys[1] * keys[2]
}


func (d *Day1) Solve2(data string) int {
	occurances, keys := d.Parse(data)

	slices.SortFunc(keys, func(i, j int) int {
		return cmp.Compare(occurances[i], occurances[j])
	})
	return keys[0] * keys[1] * keys[2]
}
