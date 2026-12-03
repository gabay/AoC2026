package main

import (
	"fmt"
	"os"
	"strings"

	"time"

	aoc2026 "gabay/aoc2026/src"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run main.go <day>")
		return
	}

	day := os.Args[1]

	dataBytes, err := os.ReadFile(day)
	if err != nil {
		fmt.Println("Cannot read day input:", err)
		return
	}

	data := strings.TrimSpace(string(dataBytes))

	fmt.Println("Solving", day)
	solver, ok := aoc2026.GetSolver(day)
	if ok != nil {
		fmt.Println("No solver for day", day)
		return
	}

	startTime1 := time.Now()
	result1 := solver.Solve1(data)
	fmt.Println("Result1:", result1)
	reportTime(startTime1)

	startTime2 := time.Now()
	result2 := solver.Solve2(data)
	fmt.Println("Result2:", result2)
	reportTime(startTime2)
}

func reportTime(startTime time.Time) {
	duration := time.Since(startTime)
	fmt.Println("Time:", duration)
}