package aoc2026

import (
	"regexp"
	"strconv"
	"strings"
)

type Day5 struct {}

func init() {
	Solvers["5"] = &Day5{}
}

type OpType int

const (
	OpTypeAppend OpType = iota
	OpTypeMul
	OpTypeDiv
	OpTypeReplace
	OpTypeOct
	OpTypeBksp
)
type Operation struct {
	opType OpType
	v1     int
	v2     int
}

func (o *Operation) Apply(value int) int {
	switch o.opType {
	case OpTypeAppend:
		return value * 10 + o.v1
	case OpTypeMul:
		return value * o.v1
	case OpTypeDiv:
		return value / o.v1
	case OpTypeReplace:
		valueStr := strconv.Itoa(value)
		valueReplaced := strings.ReplaceAll(valueStr, strconv.Itoa(o.v1), strconv.Itoa(o.v2))
		newValue, _ := strconv.Atoi(valueReplaced)
		return newValue
	case OpTypeOct:
		newValue, _ := strconv.Atoi(strconv.FormatInt(int64(value), 8))
		return newValue
	case OpTypeBksp:
		return value / 10
	default:
		panic("unknown op type")
	}
}

func (d *Day5) ParseInput(data string) []Operation {
	appendRe := regexp.MustCompile("^\\[(\\d)\\]$")
	mulRe := regexp.MustCompile("^\\[\\*(\\d)\\]$")
	divRe := regexp.MustCompile("^\\[/(\\d)\\]$")
	replaceRe := regexp.MustCompile("^\\[(\\d)->(\\d)\\]$")
	octRe := regexp.MustCompile("^\\[oct\\]$")
	bkspRe := regexp.MustCompile("^\\[bksp\\]$")

	operations := []Operation{}
	for _, opStr := range strings.Split(data, " ") {
		if match := appendRe.FindStringSubmatch(opStr); match != nil {
			v1, _ := strconv.Atoi(match[1])
			operations = append(operations, Operation{opType: OpTypeAppend, v1: v1})
		} else if match := mulRe.FindStringSubmatch(opStr); match != nil {
			v1, _ := strconv.Atoi(match[1])
			operations = append(operations, Operation{opType: OpTypeMul, v1: v1})
		} else if match := divRe.FindStringSubmatch(opStr); match != nil {
			v1, _ := strconv.Atoi(match[1])
			operations = append(operations, Operation{opType: OpTypeDiv, v1: v1})
		} else if match := replaceRe.FindStringSubmatch(opStr); match != nil {
			v1, _ := strconv.Atoi(match[1])
			v2, _ := strconv.Atoi(match[2])
			operations = append(operations, Operation{opType: OpTypeReplace, v1: v1, v2: v2})
		} else if match := octRe.FindStringSubmatch(opStr); match != nil {
			operations = append(operations, Operation{opType: OpTypeOct})
		} else if match := bkspRe.FindStringSubmatch(opStr); match != nil {
			operations = append(operations, Operation{opType: OpTypeBksp})
		} else {
			panic("unknown op type " + opStr)
		}
	}
	return operations
}

func (d *Day5) applyAll(operations []Operation, value, count int, results map[int]bool) {
	if results[value] || value > 9999 {
		return
	}
	results[value] = true
	if count == 0 {
		return
	}
	for _, operation := range operations {
		d.applyAll(operations, operation.Apply(value), count - 1, results)
	}
}

func (d *Day5) Solve1(data string) int {
	operations := d.ParseInput(data)

	valuesMap := make(map[int]bool)
	d.applyAll(operations, 0, 3, valuesMap)

	result := 0
	for value := range valuesMap {
		result += value
	}
	return result
}

func (d *Day5) Solve2(data string) int {
	operations := d.ParseInput(data)

	valuesMap := make(map[int]bool)
	d.applyAll(operations, 0, -1, valuesMap)

	result := 0
	for value := range valuesMap {
		result += value
	}
	return result

}
