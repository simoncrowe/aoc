package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	file, err := os.Open("../input/06.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	lines := []string{}
	for scanner.Scan() {
		line := scanner.Text()
		lines = append(lines, line)
	}

	graph := ParseGraph(lines)
	grid := SolveNodeLocations(graph)

	sizeX := len(grid)
	sizeY := len(grid[0])
	centre := grid[sizeX/2][sizeY/2]
	fmt.Println("Part 1:", centre)

	pattern := map[int][2]int{
		1: [2]int{47, 30},
		2: [2]int{29, 59},
		3: [2]int{56, 35},
	}
	//pattern := map[int][2]int{
	//	1: [2]int{11, 20},
	//	2: [2]int{10, 22},
	//	3: [2]int{12, 20},
	//}
	calibrated, offset := Calibrate(grid, pattern)
	//loc := getNodeLoc(calibrated, 7)
	loc := getNodeLoc(calibrated, 2026)
	result := [2]int{loc[0] + offset[0], loc[1] + offset[1]}
	fmt.Println("Part 2:", result)
}

func SolveNodeLocations(graph map[int][]int) [][]int {
	corners := []int{}
	sides := []int{}
	inner := []int{}
	for node, adj := range graph {
		if len(adj) == 4 {
			inner = append(inner, node)
		} else if len(adj) == 3 {
			sides = append(sides, node)
		} else if len(adj) == 2 {
			corners = append(corners, node)
		}
	}
	slices.Sort(corners) // Ensure determinism
	locs := map[int][2]int{}
	curNode := corners[len(corners)-1]
	corners = corners[:len(corners)-1]
	x, y := 0, 0

	var err error
	var nextNode int
	for {
		locs[curNode] = [2]int{x, y}
		x += 1
		sides, nextNode, err = popAdjacent(sides, graph, []int{curNode})
		if err == nil {
			curNode = nextNode
		} else {
			break
		}
	}
	corners, curNode, err = popAdjacent(corners, graph, []int{curNode})
	if err != nil {
		log.Fatal("Faled to find +x, -y corner.")
	}
	for {
		locs[curNode] = [2]int{x, y}
		y += 1
		sides, nextNode, err = popAdjacent(sides, graph, []int{curNode})
		if err == nil {
			curNode = nextNode
		} else {
			break
		}
	}
	corners, curNode, err = popAdjacent(corners, graph, []int{curNode})
	if err != nil {
		log.Fatal("Faled to find +x, +y corner.")
	}
	for {
		locs[curNode] = [2]int{x, y}
		x -= 1
		sides, nextNode, err = popAdjacent(sides, graph, []int{curNode})
		if err == nil {
			curNode = nextNode
		} else {
			break
		}
	}
	corners, curNode, err = popAdjacent(corners, graph, []int{curNode})
	if err != nil {
		log.Fatal("Faled to find -x, +y corner.")
	}
	for {
		locs[curNode] = [2]int{x, y}
		y -= 1
		sides, nextNode, err = popAdjacent(sides, graph, []int{curNode})
		if err == nil {
			curNode = nextNode
		} else {
			break
		}
	}
	log.Printf("Computed %d bounding locations ", len(locs))
	grid := buildGrid(locs)
	return fillGrid(grid, graph, inner)
}

func fillGrid(grid [][]int, graph map[int][]int, candidates []int) [][]int {
	sizeX := len(grid)
	sizeY := len(grid[0])
	log.Printf("Filling node locs in %dx%d grid.", sizeX, sizeY)
	var node int
	var err error
	for x := 1; x < sizeX-1; x++ {
		for y := 1; y < sizeY-1; y++ {
			neighbours := []int{grid[x-1][y], grid[x][y-1]}
			if y == sizeY-2 {
				neighbours = append(neighbours, grid[x][sizeY-1])
			}
			if x == sizeX-2 {
				neighbours = append(neighbours, grid[sizeX-1][y])
			}
			candidates, node, err = popAdjacent(candidates, graph, neighbours)
			if err != nil {
				log.Printf("Failed to place node at %d,%d. Neighbours: %v", x, y, neighbours)
				log.Fatal(err)
			}
			grid[x][y] = node
		}
	}
	return grid
}

// Pops the first matching node adjancent to specified nodes
func popAdjacent(nodes []int, graph map[int][]int, neighbours []int) ([]int, int, error) {
	set := map[int]bool{}
	for _, node := range graph[neighbours[0]] {
		set[node] = true
	}
	for _, neighbour := range neighbours[1:] {
		adj := graph[neighbour]
		for node := range maps.Keys(set) {
			if !slices.Contains(adj, node) {
				delete(set, node)
			}
		}
	}
	for i, node := range nodes {
		if set[node] {
			nodes = slices.Delete(nodes, i, i+1)
			return nodes, node, nil
		}
	}
	return nodes, 0, errors.New("No adjacent nodes found")
}

func ParseGraph(lines []string) map[int][]int {
	graph := map[int][]int{}
	for _, line := range lines {
		parts := strings.Split(line, "-")
		source := parseInt(parts[0])
		for _, rawDest := range strings.Split(parts[1], ",") {
			dest := parseInt(rawDest)
			graph[source] = append(graph[source], dest)
			graph[dest] = append(graph[dest], source)
		}
	}
	return graph
}

func parseInt(input string) int {
	result, err := strconv.Atoi(input)
	if err != nil {
		log.Fatal(err)
	}
	return result
}

func buildGrid(locs map[int][2]int) [][]int {
	maxX, maxY := 0, 0
	for _, loc := range locs {
		maxX = max(maxX, loc[0])
		maxY = max(maxY, loc[1])
	}
	grid := make([][]int, maxX+1)
	for i := range maxX + 1 {
		grid[i] = make([]int, maxY+1)
	}
	for node, loc := range locs {
		grid[loc[0]][loc[1]] = node
	}
	return grid
}

func Calibrate(grid [][]int, pattern map[int][2]int) ([][]int, [2]int) {
	nodes := slices.Collect(maps.Keys(pattern))
	slices.Sort(nodes)
	origin := nodes[0]
	offset := pattern[origin]
	relativePattern := map[int][2]int{}
	for k, v := range pattern {
		relativePattern[k] = [2]int{v[0] - offset[0], v[1] - offset[1]}
	}

	for _, shouldFlip := range []bool{false, true} {
		for rotCount := range 4 {
			transformed := duplicate(grid)
			if shouldFlip {
				log.Printf("Trying flipping with %d rotations", rotCount)
				transformed = flipY(transformed)
			} else {
				log.Printf("Trying %d rotations", rotCount)
			}
			for _ = range rotCount {
				transformed = rotate(transformed)
			}
			if check(transformed, relativePattern, origin) {
				newOffset := getNodeLoc(transformed, origin)
				offset[0] -= newOffset[0]
				offset[1] -= newOffset[1]
				return transformed, offset
			}
		}
	}

	log.Fatal("Unable to calibrate to pattern ", pattern)
	return grid, offset
}

func check(grid [][]int, pattern map[int][2]int, originId int) bool {
	sizeX := len(grid)
	sizeY := len(grid[0])
	origin := getNodeLoc(grid, originId)
	correct := true
	for node, offset := range pattern {
		x := origin[0] + offset[0]
		y := origin[1] + offset[1]
		log.Printf("Checking node %d: %d,%d", node, x, y)
		if x >= sizeX || x < 0 ||
			y >= sizeY || y < 0 ||
			grid[x][y] != node {

			correct = false
			break
		}
	}
	return correct
}

func rotate(grid [][]int) [][]int {
	grid = flipY(grid)
	return flipDiag(grid)
}
func flipDiag(grid [][]int) [][]int {
	sizeX := len(grid)
	sizeY := len(grid[0])
	flipped := scaffold(grid)
	for x := range sizeX {
		for y := range sizeY {
			flipped[x][y] = grid[y][x]
		}
	}
	return flipped
}

func flipY(grid [][]int) [][]int {
	sizeX := len(grid)
	sizeY := len(grid[0])
	flipped := scaffold(grid)
	for x := range sizeX {
		for y := range sizeY {
			flipped[x][sizeY-1-y] = grid[x][y]
		}
	}
	return flipped
}

func getNodeLoc(grid [][]int, node int) [2]int {
	sizeX := len(grid)
	sizeY := len(grid[0])
	for x := range sizeX {
		for y := range sizeY {
			if grid[x][y] == node {
				return [2]int{x, y}
			}
		}
	}
	log.Fatalf("Could not find location for node %d.", node)
	return [2]int{}
}

func duplicate(grid [][]int) [][]int {
	dup := make([][]int, len(grid))
	for i := range grid {
		dup[i] = make([]int, len(grid[i]))
		copy(dup[i], grid[i])
	}
	return dup
}

func scaffold(grid [][]int) [][]int {
	dup := make([][]int, len(grid))
	for i := range grid {
		dup[i] = make([]int, len(grid[i]))
	}
	return dup
}
