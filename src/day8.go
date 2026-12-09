package aoc2026

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type Day8 struct{}

func init() {
	Solvers["8"] = &Day8{}
}

type Password struct {
	seed   string
	start  int
	length int
}

func triangular(k int) int {
	if k%2 == 0 {
		return (k / 2) * (k + 1)
	}
	return k * ((k + 1) / 2)
}

func (p *Password) CharAt(index int) byte {
	seedLen := len(p.seed)
	for index >= seedLen {
		offset := index - seedLen
		k := int(math.Sqrt(float64(offset) * 2))
		for triangular(k+1) <= offset {
			k++
		}
		for triangular(k) > offset {
			k--
		}
		pos := offset - triangular(k)
		index = 2*k - pos
	}
	return p.seed[index]
}

func (p *Password) Evaluate() string {
	builder := strings.Builder{}
	builder.Grow(p.length)
	for i := 0; i < p.length; i++ {
		builder.WriteByte(p.CharAt(p.start + i))
	}
	return builder.String()
}

func (d *Day8) ParseInput(data string) Password {
	lines := strings.Split(data, "\n")
	seed := strings.ReplaceAll(lines[0], "Seed: ", "")
	start, err := strconv.Atoi(strings.ReplaceAll(lines[1], "Password start: ", ""))
	PanicOnErr(err)
	length, err := strconv.Atoi(strings.ReplaceAll(lines[2], "Password length: ", ""))
	PanicOnErr(err)

	return Password{seed: seed, start: start - 1, length: length}
}

func (d *Day8) Solve1(data string) int {
	password := d.ParseInput(data)
	fmt.Println("Part 1 solution:", password.Evaluate())
	return 0
}
func (d *Day8) Solve2(data string) int {
	password := d.ParseInput(data)
	password.start += 100000000000000
	fmt.Println("Part 2 solution:", password.Evaluate())
	return 0
}
