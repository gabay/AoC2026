package aoc2026

import (
	"fmt"
	"math/bits"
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
	// mainboard.Print()
	return mainboard.Calculate()
}

const (
	dirU = 1 << 0
	dirL = 1 << 1
	dirD = 1 << 2
	dirR = 1 << 3
)

var shapeChars = [6]byte{'|', '-', 'F', '7', 'L', 'J'}
var shapeMasks = [6]uint8{
	dirU | dirD, // |
	dirL | dirR, // -
	dirD | dirR, // F
	dirL | dirD, // 7
	dirU | dirR, // L
	dirU | dirL, // J
}

func charToMask(ch byte) uint8 {
	switch ch {
	case '|':
		return dirU | dirD
	case '-':
		return dirL | dirR
	case 'F':
		return dirD | dirR
	case '7':
		return dirL | dirD
	case 'L':
		return dirU | dirR
	case 'J':
		return dirU | dirL
	default:
		return 0
	}
}

type dsuUndo struct {
	child  int
	parent int
}

type solver2 struct {
	m               *Mainboard
	h, w            int
	totalTraceCells int
	emptyCount      int
	emptyCells      []int

	parent    []int
	compSize  []int
	dsuStack  []dsuUndo
	cellStack []int
}

func newSolver2(m *Mainboard) (*solver2, bool) {
	h := len(m.cells)
	w := len(m.cells[0])
	n := h * w

	s := &solver2{
		m:         m,
		h:         h,
		w:         w,
		parent:    make([]int, n),
		compSize:  make([]int, n),
		dsuStack:  make([]dsuUndo, 0, n),
		cellStack: make([]int, 0, n),
	}

	for i := 0; i < n; i++ {
		s.parent[i] = i
		s.compSize[i] = 1
	}

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			ch := m.cells[y][x]
			if ch == '#' {
				continue
			}
			s.totalTraceCells++
			if ch == '.' {
				s.emptyCount++
				s.emptyCells = append(s.emptyCells, y*w+x)
			}
		}
	}

	// Build initial DSU components for already-placed traces
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			ch := m.cells[y][x]
			if ch == '#' || ch == '.' {
				continue
			}
			pm := charToMask(ch)
			idx := y*w + x
			if pm&dirR != 0 {
				if x+1 >= w || m.cells[y][x+1] == '#' {
					return nil, false
				}
				if m.cells[y][x+1] != '.' {
					if charToMask(m.cells[y][x+1])&dirL == 0 {
						return nil, false
					}
					if !s.union(idx, idx+1) {
						if s.compSize[s.find(idx)] < s.totalTraceCells {
							return nil, false
						}
					}
				}
			}
			if pm&dirD != 0 {
				if y+1 >= h || m.cells[y+1][x] == '#' {
					return nil, false
				}
				if m.cells[y+1][x] != '.' {
					if charToMask(m.cells[y+1][x])&dirU == 0 {
						return nil, false
					}
					if !s.union(idx, idx+w) {
						if s.compSize[s.find(idx)] < s.totalTraceCells {
							return nil, false
						}
					}
				}
			}
		}
	}

	return s, true
}

func (s *solver2) find(x int) int {
	for s.parent[x] != x {
		x = s.parent[x]
	}
	return x
}

func (s *solver2) union(a, b int) bool {
	ra, rb := s.find(a), s.find(b)
	if ra == rb {
		return false
	}
	if s.compSize[ra] < s.compSize[rb] {
		ra, rb = rb, ra
	}
	s.dsuStack = append(s.dsuStack, dsuUndo{child: rb, parent: ra})
	s.parent[rb] = ra
	s.compSize[ra] += s.compSize[rb]
	return true
}

func (s *solver2) rollback(cellMark, dsuMark int) {
	for len(s.cellStack) > cellMark {
		idx := s.cellStack[len(s.cellStack)-1]
		s.cellStack = s.cellStack[:len(s.cellStack)-1]
		s.m.cells[idx/s.w][idx%s.w] = '.'
		s.emptyCount++
	}
	for len(s.dsuStack) > dsuMark {
		u := s.dsuStack[len(s.dsuStack)-1]
		s.dsuStack = s.dsuStack[:len(s.dsuStack)-1]
		s.compSize[u.parent] -= s.compSize[u.child]
		s.parent[u.child] = u.child
	}
}

func (s *solver2) validMask(y, x int) (candMask uint8, connCount int) {
	var mustConn, mustDis uint8
	var nb [4]int
	var nbTrace [4]bool

	// U
	if y == 0 || s.m.cells[y-1][x] == '#' {
		mustDis |= dirU
	} else if ch := s.m.cells[y-1][x]; ch != '.' {
		if charToMask(ch)&dirD != 0 {
			mustConn |= dirU
			nb[0] = (y-1)*s.w + x
			nbTrace[0] = true
		} else {
			mustDis |= dirU
		}
	}
	// L
	if x == 0 || s.m.cells[y][x-1] == '#' {
		mustDis |= dirL
	} else if ch := s.m.cells[y][x-1]; ch != '.' {
		if charToMask(ch)&dirR != 0 {
			mustConn |= dirL
			nb[1] = y*s.w + (x - 1)
			nbTrace[1] = true
		} else {
			mustDis |= dirL
		}
	}
	// D
	if y+1 >= s.h || s.m.cells[y+1][x] == '#' {
		mustDis |= dirD
	} else if ch := s.m.cells[y+1][x]; ch != '.' {
		if charToMask(ch)&dirU != 0 {
			mustConn |= dirD
			nb[2] = (y+1)*s.w + x
			nbTrace[2] = true
		} else {
			mustDis |= dirD
		}
	}
	// R
	if x+1 >= s.w || s.m.cells[y][x+1] == '#' {
		mustDis |= dirR
	} else if ch := s.m.cells[y][x+1]; ch != '.' {
		if charToMask(ch)&dirL != 0 {
			mustConn |= dirR
			nb[3] = y*s.w + (x + 1)
			nbTrace[3] = true
		} else {
			mustDis |= dirR
		}
	}

	connCount = bits.OnesCount8(mustConn)
	for i, pm := range shapeMasks {
		if (pm&mustConn) != mustConn || (pm&mustDis) != 0 {
			continue
		}
		// Check if this shape would close a premature loop
		var roots [2]int
		rCount := 0
		for d := 0; d < 4; d++ {
			if pm&(1<<d) != 0 && nbTrace[d] {
				roots[rCount] = s.find(nb[d])
				rCount++
			}
		}
		if rCount == 2 && roots[0] == roots[1] {
			if s.compSize[roots[0]]+1 < s.totalTraceCells {
				continue
			}
		}
		candMask |= 1 << i
	}
	return candMask, connCount
}

func (s *solver2) placeAndPropagate(startIdx int, shapeIdx int) bool {
	queue := []int{}

	assign := func(idx, si int) bool {
		y, x := idx/s.w, idx%s.w
		s.m.cells[y][x] = shapeChars[si]
		s.cellStack = append(s.cellStack, idx)
		s.emptyCount--

		pm := shapeMasks[si]
		if pm&dirU != 0 && y > 0 {
			if ch := s.m.cells[y-1][x]; ch == '.' {
				queue = append(queue, idx-s.w)
			} else if ch != '#' {
				if !s.union(idx, idx-s.w) && s.compSize[s.find(idx)] < s.totalTraceCells {
					return false
				}
			}
		} else if y > 0 && s.m.cells[y-1][x] == '.' {
			queue = append(queue, idx-s.w)
		}

		if pm&dirL != 0 && x > 0 {
			if ch := s.m.cells[y][x-1]; ch == '.' {
				queue = append(queue, idx-1)
			} else if ch != '#' {
				if !s.union(idx, idx-1) && s.compSize[s.find(idx)] < s.totalTraceCells {
					return false
				}
			}
		} else if x > 0 && s.m.cells[y][x-1] == '.' {
			queue = append(queue, idx-1)
		}

		if pm&dirD != 0 && y+1 < s.h {
			if ch := s.m.cells[y+1][x]; ch == '.' {
				queue = append(queue, idx+s.w)
			} else if ch != '#' {
				if !s.union(idx, idx+s.w) && s.compSize[s.find(idx)] < s.totalTraceCells {
					return false
				}
			}
		} else if y+1 < s.h && s.m.cells[y+1][x] == '.' {
			queue = append(queue, idx+s.w)
		}

		if pm&dirR != 0 && x+1 < s.w {
			if ch := s.m.cells[y][x+1]; ch == '.' {
				queue = append(queue, idx+1)
			} else if ch != '#' {
				if !s.union(idx, idx+1) && s.compSize[s.find(idx)] < s.totalTraceCells {
					return false
				}
			}
		} else if x+1 < s.w && s.m.cells[y][x+1] == '.' {
			queue = append(queue, idx+1)
		}

		return true
	}

	if startIdx >= 0 {
		if !assign(startIdx, shapeIdx) {
			return false
		}
	} else {
		// Initial propagation over all empty cells
		for _, idx := range s.emptyCells {
			queue = append(queue, idx)
		}
	}

	for len(queue) > 0 {
		idx := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		y, x := idx/s.w, idx%s.w
		if s.m.cells[y][x] != '.' {
			continue
		}
		mask, _ := s.validMask(y, x)
		cnt := bits.OnesCount8(mask)
		if cnt == 0 {
			return false
		}
		if cnt == 1 {
			si := bits.TrailingZeros8(mask)
			if !assign(idx, si) {
				return false
			}
		}
	}
	return true
}

func (s *solver2) search() bool {
	if s.emptyCount == 0 {
		return true
	}

	bestIdx := -1
	var bestMask uint8
	bestCnt := 7
	bestConn := -1

	for _, idx := range s.emptyCells {
		y, x := idx/s.w, idx%s.w
		if s.m.cells[y][x] != '.' {
			continue
		}
		mask, conn := s.validMask(y, x)
		cnt := bits.OnesCount8(mask)
		if cnt == 0 {
			return false
		}
		if cnt < bestCnt || (cnt == bestCnt && conn > bestConn) {
			bestIdx = idx
			bestMask = mask
			bestCnt = cnt
			bestConn = conn
			if cnt == 1 {
				break
			}
		}
	}

	if bestIdx == -1 {
		return true
	}

	for si := 0; si < 6; si++ {
		if bestMask&(1<<si) == 0 {
			continue
		}
		cellMark := len(s.cellStack)
		dsuMark := len(s.dsuStack)
		if s.placeAndPropagate(bestIdx, si) && s.search() {
			return true
		}
		s.rollback(cellMark, dsuMark)
	}
	return false
}

func (d *Day9) Solve2(data string) int {
	mainboard := d.ParseInput(data)
	mainboard.Fill1()
	s, ok := newSolver2(&mainboard)
	if !ok || !s.placeAndPropagate(-1, 0) || !s.search() {
		panic("No solution")
	}
	// mainboard.Print()
	return mainboard.Calculate()
}
