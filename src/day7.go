package aoc2026

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/aclements/go-z3/z3"
)

type Day7 struct {
	positions map[string]Point
}

func init() {
	Solvers["7"] = &Day7{positions: make(map[string]Point)}
}

type DeltaFromId struct {
	Delta  Point
	FromId string
}

type Between struct {
	Id1 string
	Id2 string
}

type Instruction struct {
	Id        string
	IsAt      *Point
	IsAtDelta *DeltaFromId
	IsBetween *Between
}

func (i *Instruction) Dependencies() []string {
	if i.IsAtDelta != nil {
		return []string{i.IsAtDelta.FromId}
	} else if i.IsBetween != nil {
		return []string{i.IsBetween.Id1, i.IsBetween.Id2}
	}
	return nil
}
func (i *Instruction) Variables() []string {
	vars := i.Dependencies()
	if vars == nil {
		return []string{i.Id}
	}
	vars = append(vars, i.Id)
	return vars
}

func (i *Instruction) TryEvaluate(positions map[string]Point) *Point {
	if i.IsAt != nil {
		return i.IsAt
	}
	if i.IsAtDelta != nil {
		from, ok := positions[i.IsAtDelta.FromId]
		if !ok {
			return nil
		}
		return &Point{from.x + i.IsAtDelta.Delta.x, from.y + i.IsAtDelta.Delta.y}
	}
	if i.IsBetween != nil {
		id1, ok := positions[i.IsBetween.Id1]
		if !ok {
			return nil
		}
		id2, ok := positions[i.IsBetween.Id2]
		if !ok {
			return nil
		}
		return &Point{(id1.x + id2.x) / 2, (id1.y + id2.y) / 2}
	}
	return nil
}

func (d *Day7) ParseInputToList(data string) []Instruction {
	instructions := []Instruction{}
	IsAtRegex := regexp.MustCompile(`(\w+) is at (\d+),(\d+)`)
	IsAtDeltaRegex := regexp.MustCompile(`(\w+) is ([+-]\d+),([+-]\d+) from (\w+)`)
	IsBetweenRegex := regexp.MustCompile(`(\w+) is between (\w+) and (\w+)`)
	for _, line := range strings.Split(data, "\n") {
		if match := IsAtRegex.FindStringSubmatch(line); match != nil {
			x, _ := strconv.Atoi(match[2])
			y, _ := strconv.Atoi(match[3])
			instructions = append(instructions, Instruction{
				Id:   match[1],
				IsAt: &Point{x, y},
			})
		} else if match := IsAtDeltaRegex.FindStringSubmatch(line); match != nil {
			x, _ := strconv.Atoi(match[2])
			y, _ := strconv.Atoi(match[3])
			instructions = append(instructions, Instruction{
				Id:        match[1],
				IsAtDelta: &DeltaFromId{Delta: Point{x, y}, FromId: match[4]},
			})
		} else if match := IsBetweenRegex.FindStringSubmatch(line); match != nil {
			instructions = append(instructions, Instruction{
				Id:        match[1],
				IsBetween: &Between{Id1: match[2], Id2: match[3]},
			})
		} else {
			panic("Cannot parse line: " + line)
		}
	}
	return instructions
}

func (d *Day7) ParseInputToMap(data string) map[string]Instruction {
	instructions := make(map[string]Instruction)
	for _, instruction := range d.ParseInputToList(data) {
		instructions[instruction.Id] = instruction
	}
	return instructions
}

func (d *Day7) GetPosition(instructions map[string]Instruction, id string) Point {
	if _, exists := d.positions[id]; !exists {
		instruction, ok := instructions[id]
		if !ok {
			panic("Cannot find instruction for " + id)
		}
		for _, dep := range instruction.Dependencies() {
			_ = d.GetPosition(instructions, dep)
		}
		d.positions[id] = *instruction.TryEvaluate(d.positions)
	}
	return d.positions[id]
}

func (d *Day7) Solve1(data string) int {
	instructions := d.ParseInputToMap(data)
	position := d.GetPosition(instructions, "SHOVEL")
	fmt.Printf("SHOVEL position: %v,%v\n", position.x, position.y)
	return position.x*1000000 + position.y
}

func (d *Day7) Z3Solve(instructions []Instruction, id string) Point {
	ctx := z3.NewContext(nil)
	vars := make(map[string]z3.Real)
	for _, inst := range instructions {
		for _, varName := range inst.Variables() {
			varX := varName + "_X"
			varY := varName + "_Y"
			if _, exists := vars[varX]; !exists {
				vars[varX] = ctx.RealConst(varX)
				vars[varY] = ctx.RealConst(varY)
			}
		}
	}

	s := z3.NewSolver(ctx)
	two := ctx.FromInt(2, ctx.RealSort()).(z3.Real)
	for _, inst := range instructions {
		if inst.IsAt != nil {
			x := ctx.FromInt(int64(inst.IsAt.x), ctx.RealSort()).(z3.Real)
			y := ctx.FromInt(int64(inst.IsAt.y), ctx.RealSort()).(z3.Real)
			s.Assert(vars[inst.Id+"_X"].Eq(x))
			s.Assert(vars[inst.Id+"_Y"].Eq(y))
		} else if inst.IsAtDelta != nil {
			deltaX := ctx.FromInt(int64(inst.IsAtDelta.Delta.x), ctx.RealSort()).(z3.Real)
			deltaY := ctx.FromInt(int64(inst.IsAtDelta.Delta.y), ctx.RealSort()).(z3.Real)
			fromId := inst.IsAtDelta.FromId
			s.Assert(vars[inst.Id+"_X"].Eq(vars[fromId+"_X"].Add(deltaX)))
			s.Assert(vars[inst.Id+"_Y"].Eq(vars[fromId+"_Y"].Add(deltaY)))
		} else if inst.IsBetween != nil {
			id1 := inst.IsBetween.Id1
			id2 := inst.IsBetween.Id2
			s.Assert(vars[inst.Id+"_X"].Mul(two).Eq(vars[id1+"_X"].Add(vars[id2+"_X"])))
			s.Assert(vars[inst.Id+"_Y"].Mul(two).Eq(vars[id1+"_Y"].Add(vars[id2+"_Y"])))
		} else {
			panic("Cannot format instruction")
		}
	}

	sat, err := s.Check()
	if err != nil {
		panic(err)
	}
	if !sat {
		fmt.Printf("Unsat with %d relevant instructions\n", len(instructions))
		s2 := z3.NewSolver(ctx)
		for i, inst := range instructions {
			s2.Push()
			if inst.IsAt != nil {
				x := ctx.FromInt(int64(inst.IsAt.x), ctx.RealSort()).(z3.Real)
				y := ctx.FromInt(int64(inst.IsAt.y), ctx.RealSort()).(z3.Real)
				s2.Assert(vars[inst.Id+"_X"].Eq(x))
				s2.Assert(vars[inst.Id+"_Y"].Eq(y))
			} else if inst.IsAtDelta != nil {
				deltaX := ctx.FromInt(int64(inst.IsAtDelta.Delta.x), ctx.RealSort()).(z3.Real)
				deltaY := ctx.FromInt(int64(inst.IsAtDelta.Delta.y), ctx.RealSort()).(z3.Real)
				fromId := inst.IsAtDelta.FromId
				s2.Assert(vars[inst.Id+"_X"].Eq(vars[fromId+"_X"].Add(deltaX)))
				s2.Assert(vars[inst.Id+"_Y"].Eq(vars[fromId+"_Y"].Add(deltaY)))
			} else if inst.IsBetween != nil {
				id1 := inst.IsBetween.Id1
				id2 := inst.IsBetween.Id2
				s2.Assert(vars[inst.Id+"_X"].Mul(two).Eq(vars[id1+"_X"].Add(vars[id2+"_X"])))
				s2.Assert(vars[inst.Id+"_Y"].Mul(two).Eq(vars[id1+"_Y"].Add(vars[id2+"_Y"])))
			}
			if ok, _ := s2.Check(); !ok {
				fmt.Printf("Conflict at instruction %d: %+v\n", i, inst)
				s2.Pop()
			}
		}
		panic("No solution 1")
	}

	ratX, okX := s.Model().Eval(vars[id+"_X"], true).(z3.Real).AsBigRat()
	ratY, okY := s.Model().Eval(vars[id+"_Y"], true).(z3.Real).AsBigRat()
	if !okX || !okY || !ratX.IsInt() || !ratY.IsInt() {
		fmt.Println(okX, okY, ratX, ratY)
		panic("No solution 2")
	}
	// fmt.Println(s.Model())
	result := Point{x: int(ratX.Num().Int64()), y: int(ratY.Num().Int64())}
	return result

}

func (d *Day7) Solve2(data string) int {
	instructions := d.ParseInputToList(data)
	position := d.Z3Solve(instructions, "X")
	fmt.Printf("X position: %v,%v\n", position.x, position.y)
	return position.x*1000000 + position.y
}
