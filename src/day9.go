package aoc2026

import (
	"container/list"
	"fmt"
	"strings"
)

type Day9 struct{}

func init() {
	Solvers["9"] = &Day9{}
}

type Mainboard struct {
	cells [][]byte
}

func (m *Mainboard) Get(y, x int) byte {
	if y < 0 || y >= len(m.cells) {
		return '#'
	}
	row := m.cells[y]
	if x < 0 || x >= len(row) {
		return '#'
	}
	return row[x]
}

func (m *Mainboard) Print() {
	for _, row := range m.cells {
		fmt.Println(string(row))
	}
}

func (m *Mainboard) Fill1() []Point {
	// Fill all cells you can be sure about
	changed := []Point{}
	for {
		foundAnything := false
		for y, row := range m.cells {
			for x, cell := range row {
				if cell != '.' {
					continue
				}
				value := m.AssignIfSure(m.Get(y-1, x), m.Get(y, x-1), m.Get(y+1, x), m.Get(y, x+1))
				if value != 0 {
					m.cells[y][x] = value
					changed = append(changed, Point{x: x, y: y})
					foundAnything = true
				}
			}
		}
		if !foundAnything {
			return changed
		}
	}
}

func (m *Mainboard) AssignIfSure(up, left, down, right byte) byte {
	upConn := strings.IndexByte("|F7", up) != -1
	upDis := strings.IndexByte("#-LJ", up) != -1
	leftConn := strings.IndexByte("-FL", left) != -1
	leftDis := strings.IndexByte("#|7J", left) != -1
	downConn := strings.IndexByte("|LJ", down) != -1
	downDis := strings.IndexByte("#-F7", down) != -1
	rightConn := strings.IndexByte("-7J", right) != -1
	rightDis := strings.IndexByte("#|FL", right) != -1
	switch {
	case (upConn && leftConn) || (downDis && rightDis):
		return 'J'
	case (upConn && downConn) || (rightDis && leftDis):
		return '|'
	case (upConn && rightConn) || (downDis && leftDis):
		return 'L'
	case (leftConn && downConn) || (upDis && rightDis):
		return '7'
	case (leftConn && rightConn) || (upDis && downDis):
		return '-'
	case (downConn && rightConn) || (upDis && leftDis):
		return 'F'
	}
	return 0
}

func (m *Mainboard) Calculate() int {
	cost := map[byte]int{
		'#': 0,
		'.': 0,
		'|': 2,
		'-': 3,
		'F': 5,
		'7': 7,
		'L': 11,
		'J': 13,
	}
	result := 0
	for y, row := range m.cells {
		for x, cell := range row {
			result += cost[cell] * (x*1000 + y + 1)
		}
	}
	return result
}

func (d *Day9) ParseInput(data string) Mainboard {
	cells := [][]byte{}
	for _, line := range strings.Split(data, "\n") {
		cells = append(cells, []byte(line))
	}
	return Mainboard{cells: cells}
}

func (d *Day9) Solve1(data string) int {
	mainboard := d.ParseInput(data)
	mainboard.Fill1()
	mainboard.Print()
	return mainboard.Calculate()
}

func (m *Mainboard) Fill2(p *Point) bool {
	if p == nil {
		// no more empty cells - success
		return true
	}

	x, y := p.x, p.y
	// fmt.Println(y, x)

	for _, assignment := range "|-F7LJ" {
		m.cells[y][x] = byte(assignment)
		if !m.IsValid(y, x) {
			// invalid - try next assignment
			continue
		}
		changed := m.Fill1()
		valid := true
		for _, p := range changed {
			if !m.IsValid(p.y, p.x) {
				valid = false
				break
			}
		}
		if !valid {
			m.Unset(changed)
			continue
		}
		nextP := m.GetEmptyCell()
		if nextP != nil && m.IsLoopClosed(y, x) {
			// loop closed but there are more cells to fill - try next assignment
			m.Unset(changed)
			continue
		}
		if m.Fill2(nextP) {
			// filling succeeded - report success
			return true
		}
		m.Unset(changed)
	}
	// all assignments failed - report failure
	m.cells[y][x] = '.'
	return false
}

func (m *Mainboard) IsValid(y, x int) bool {
	// check that cell is connected in a valid way
	upConn := strings.IndexByte("|F7.", m.Get(y-1, x)) != -1
	upDis := strings.IndexByte("-LJ.#", m.Get(y-1, x)) != -1
	leftConn := strings.IndexByte("-FL.", m.Get(y, x-1)) != -1
	leftDis := strings.IndexByte("|7J.#", m.Get(y, x-1)) != -1
	downConn := strings.IndexByte("|LJ.", m.Get(y+1, x)) != -1
	downDis := strings.IndexByte("-F7.#", m.Get(y+1, x)) != -1
	rightConn := strings.IndexByte("-7J.", m.Get(y, x+1)) != -1
	rightDis := strings.IndexByte("|FL.#", m.Get(y, x+1)) != -1
	switch m.cells[y][x] {
	case '|':
		return upConn && downConn && leftDis && rightDis
	case '-':
		return leftConn && rightConn && upDis && downDis
	case 'F':
		return downConn && rightConn && upDis && leftDis
	case '7':
		return leftConn && downConn && upDis && rightDis
	case 'L':
		return upConn && rightConn && downDis && leftDis
	case 'J':
		return upConn && leftConn && downDis && rightDis
	default:
		fmt.Println("ERROR: Unexpected cell value:", m.cells[y][x])
		return false
	}
}

func (m *Mainboard) GetEmptyCell() *Point {
	for y, row := range m.cells {
		for x, cell := range row {
			if cell == '.' {
				return &Point{x: x, y: y}
			}
		}
	}
	return nil
}

func (m *Mainboard) Unset(points []Point) {
	for _, p := range points {
		m.cells[p.y][p.x] = '.'
	}
}
func (m *Mainboard) IsLoopClosed(y, x int) bool {
	open := list.New()
	open.PushBack(Point{x: x, y: y})
	loopPoints := make(map[Point]bool)
	for open.Len() > 0 {
		element := open.Front()
		open.Remove(element)
		p, _ := element.Value.(Point)
		if !loopPoints[p] {
			loopPoints[p] = true
			switch m.cells[p.y][p.x] {
			case '|':
				open.PushBack(Point{x: p.x, y: p.y - 1})
				open.PushBack(Point{x: p.x, y: p.y + 1})
			case '-':
				open.PushBack(Point{x: p.x - 1, y: p.y})
				open.PushBack(Point{x: p.x + 1, y: p.y})
			case 'F':
				open.PushBack(Point{x: p.x, y: p.y + 1})
				open.PushBack(Point{x: p.x + 1, y: p.y})
			case '7':
				open.PushBack(Point{x: p.x, y: p.y + 1})
				open.PushBack(Point{x: p.x - 1, y: p.y})
			case 'L':
				open.PushBack(Point{x: p.x, y: p.y - 1})
				open.PushBack(Point{x: p.x + 1, y: p.y})
			case 'J':
				open.PushBack(Point{x: p.x, y: p.y - 1})
				open.PushBack(Point{x: p.x - 1, y: p.y})
			case '.':
				// loop is open
				return false
			default:
				panic("Unknown cell value")
			}
		}
	}
	// loop is closed
	return true
}

// func (m *Mainboard) IsOneLoop() bool {
// 	relevantPoints := []Point{}
// 	for y, row := range m.cells {
// 		for x, cell := range row {
// 			if strings.IndexByte("|-F7LJ", cell) != -1 {
// 				relevantPoints = append(relevantPoints, Point{x: x, y: y})
// 			}
// 		}
// 	}
//
// 	open := list.New()
// 	open.PushBack(relevantPoints[0])
// 	loopPoints := make(map[Point]bool)
// 	for open.Len() > 0 {
// 		element := open.Front()
// 		open.Remove(element)
// 		p, _ := element.Value.(Point)
// 		if !loopPoints[p] {
// 			loopPoints[p] = true
// 			switch m.cells[p.y][p.x] {
// 			case '|':
// 				open.PushBack(Point{x: p.x, y: p.y - 1})
// 				open.PushBack(Point{x: p.x, y: p.y + 1})
// 			case '-':
// 				open.PushBack(Point{x: p.x - 1, y: p.y})
// 				open.PushBack(Point{x: p.x + 1, y: p.y})
// 			case 'F':
// 				open.PushBack(Point{x: p.x, y: p.y + 1})
// 				open.PushBack(Point{x: p.x + 1, y: p.y})
// 			case '7':
// 				open.PushBack(Point{x: p.x, y: p.y + 1})
// 				open.PushBack(Point{x: p.x - 1, y: p.y})
// 			case 'L':
// 				open.PushBack(Point{x: p.x, y: p.y - 1})
// 				open.PushBack(Point{x: p.x + 1, y: p.y})
// 			case 'J':
// 				open.PushBack(Point{x: p.x, y: p.y - 1})
// 				open.PushBack(Point{x: p.x - 1, y: p.y})
// 			default:
// 				panic("Unknown cell value")
// 			}
// 		}
// 	}
// 	return len(loopPoints) == len(relevantPoints)
// }

func (d *Day9) Solve2(data string) int {
	mainboard := d.ParseInput(data)
	mainboard.Fill1()
	if !mainboard.Fill2(mainboard.GetEmptyCell()) {
		panic("No solution")
	}
	mainboard.Print()
	return mainboard.Calculate()
}
