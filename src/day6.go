package aoc2026

import (
	"container/list"
	"fmt"
	"strconv"
	"strings"
)

type Day6 struct {}

func init() {
	Solvers["6"] = &Day6{}
}

func (d *Day6) ParseInput(data string) map[int][]int {
	edges := make(map[int][]int)
	for _, line := range strings.Split(data, "\n") {
		parts := strings.Split(line, "-")
		src, _ := strconv.Atoi(parts[0])
		dstStrs := strings.Split(parts[1], ",")
		for _, dstStr := range dstStrs {
			dst, _ := strconv.Atoi(dstStr)
			if edges[src] == nil {
				edges[src] = []int{}
			}
			edges[src] = append(edges[src], dst)
			if edges[dst] == nil {
				edges[dst] = []int{}
			}
			edges[dst] = append(edges[dst], src)
		}
	}
	return edges
}

func (d *Day6) FindCorners(edges map[int][]int) []int {
	corners := []int{}
	for src, dsts := range edges {
		if len(dsts) == 2 {
			corners = append(corners, src)
		}
	}
	return corners
}

func (d *Day6) FindCenter(edges map[int][]int) int {
	// find center node by running BFS from all corners simultaneously
	corners := d.FindCorners(edges)

	// run BFS from all corners
	open := list.New()
	for _, corner := range corners {
		open.PushBack(corner)
	}
	seen := make(map[int]bool)
	last := -1
	for open.Len() > 0 {
		// pop first open element
		node := open.Front()
		open.Remove(node)
		nodeValue := node.Value.(int)
		if seen[nodeValue] {
			continue
		}
		seen[nodeValue] = true

		// log the last seen node
		last = nodeValue

		// open neighbors
		for _, neighbor := range edges[nodeValue] {
			open.PushBack(neighbor)
		}
	}

	return last
}

func (d *Day6) Solve1(data string) int {
	edges := d.ParseInput(data)
	return d.FindCenter(edges)
}

func (d *Day6) GetCoordinatesOf2026(edges map[int][]int) Point {
	coordinates := make(map[int]Point)

	// 1 - find a "top" edge
	corners := d.FindCorners(edges)
	corner1 := corners[0]
	topRow := []int{corner1, edges[corner1][0]}
	coordinates[corner1] = Point{0, 0}
	for i := 1; len(edges[topRow[i]]) > 2; i++ {
		node := topRow[i]
		coordinates[node] = Point{x: i, y: 0}
		for _, neighbor := range edges[node] {
			if _, exists := coordinates[neighbor]; !exists && len(edges[neighbor]) < 4 {
				topRow = append(topRow, neighbor)
			}
		}
	}

	// 2 - assign coordinates to all nodes based on the edge
	currentRow := topRow
	for len(coordinates) < len(edges) {
		nextRow := []int{}
		for _, node := range currentRow {
			coords := coordinates[node]
			for _, neighbor := range edges[node] {
				if _, exists := coordinates[neighbor]; !exists {
					coordinates[neighbor] = Point{x: coords.x, y: coords.y + 1}
					nextRow = append(nextRow, neighbor)
				}
			}
		}
		currentRow = nextRow
	}

	// 3 - shift/rotate until points match the question input
	coords1 := coordinates[1]
	coords2 := coordinates[2]
	coords3 := coordinates[3]
	expected1 := Point{47, 30}
	expected2 := Point{29, 59}
	expected3 := Point{56, 35}

	center := d.FindCenter(edges)
	centerCoords := coordinates[center]

	for _, flipx := range []bool{false, true} {
		for _, flipy := range []bool{false, true} {
			for _, rotate := range []int{0, 1, 2, 3} {
				for dx := -50; dx <= 50; dx++ {
					for dy := -50; dy <= 50; dy++ {
						transformer := NewTransformer(centerCoords, flipx, flipy, rotate, Point{dx, dy})
						transformed1 := transformer.Transform(coords1)
						transformed2 := transformer.Transform(coords2)
						transformed3 := transformer.Transform(coords3)
						if transformed1 == expected1 && transformed2 == expected2 && transformed3 == expected3 {
							fmt.Printf("Transformer: center=%v, flipx=%v, flipy=%v, rotate=%v, translate=%v\n",
									   transformer.center,
									   transformer.flipx,
									   transformer.flipy,
									   transformer.rotate,
									   transformer.translate)
							// 4 - return coordinates of point 2026
							return transformer.Transform(coordinates[2026])
						}
					}
				}
			}
		}
	}

	panic("Could not find correct orientation")
}

type Transformer struct {
	center    Point
	flipx     bool
	flipy     bool
	rotate    int
	translate Point
}

func NewTransformer(center Point, flipx bool, flipy bool, rotate int, translate Point) *Transformer {
	return &Transformer{center: center, flipx: flipx, flipy: flipy, rotate: rotate, translate: translate}
}

func (t *Transformer) Transform(coords Point) Point {
	// subtract center point
	newCoords := Point{x: coords.x - t.center.x, y: coords.y - t.center.y}
	if t.flipx {
		newCoords.x = -newCoords.x
	}
	if t.flipy {
		newCoords.y = -newCoords.y
	}
	for i := 0; i < t.rotate; i++ {
		newCoords.x, newCoords.y = newCoords.y, -newCoords.x
	}
	newCoords.x += t.translate.x
	newCoords.y += t.translate.y
	// re-add center point
	return Point{x: newCoords.x + t.center.x, y: newCoords.y + t.center.y}
}

func (d *Day6) Solve2(data string) int {
	edges := d.ParseInput(data)
	coords := d.GetCoordinatesOf2026(edges)
	fmt.Printf("Coords of ID 2026: %d,%d\n", coords.x, coords.y)
	return coords.x * 1000 + coords.y
}
