package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"

	"github.com/simoncrowe/aoc/2026/go/internal/grids"
	"github.com/simoncrowe/aoc/2026/go/internal/vec"
)

const (
	path         = "."
	crystal      = "#"
	robot        = "@"
	shelter      = "S"
	shelteredBot = "$"
)

type node struct {
	loc vec.Vec2
	val string
}

type graph map[node]map[node]bool

func main() {
	file, err := os.Open("../input/10-test.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	lines := []string{}
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	regions := parse(lines)
	graphs := []graph{}
	for _, grid := range regions {
		graph := buildGraph(grid)
		graphs = append(graphs, graph)
	}

	prod := 1
	for i, graph := range graphs {
		paths := shortestPaths(graph)
		sum := 0
		for _, path := range paths {
			sum += len(path) - 1
		}
		log.Printf("Lengths grid %d: %d", i, sum)
		prod *= sum
	}
	fmt.Println("Part 1 answer:", prod)

	lsProd := 1
	for _, grid := range regions {
		dirs := solveLockstep(grid)
		lsProd *= len(dirs)
	}
	fmt.Println("Part 2 answer:", lsProd)
}

func solveLockstep(in *grids.TextGrid) []vec.Vec2 {
	grid := in.Copy()
	dirs := []vec.Vec2{}
	for _ = range 10 {
		dir := slices.MinFunc(vec.Dirs2, func(a, b vec.Vec2) int {
			gridA, gridB := moveBots(grid, a), moveBots(grid, b)
			gA, gB := buildGraph(gridA), buildGraph(gridB)
			pA, pB := shortestPaths(gA), shortestPaths(gB)
			sumA, sumB := 0, 0
			for _, p := range pA {
				sumA += len(p) - 1
			}
			for _, p := range pB {
				sumB += len(p) - 1
			}
			log.Printf("Sum of paths for dir %v: %d", a, sumA)
			log.Printf("Sum of paths for dir %v: %d", b, sumB)
			return cmp.Compare(sumA, sumB)
		})
		dirs = append(dirs, dir)
		grid = moveBots(grid, dir)
		g := buildGraph(grid)

		sum := 0
		for _, p := range shortestPaths(g) {
			sum += len(p) - 1
		}
		log.Printf("Chose direction: %v", dir)
		log.Printf("Sum of shortest paths: %d", sum)
		grid.Print()
		if sum == 0 {
			break
		}
	}
	return dirs
}

func shortestPaths(g graph) [][]node {
	shortest := [][]node{}
	starts := []node{}
	ends := []node{}
	for _, n := range slices.SortedFunc(maps.Keys(g), cmpNodes) {
		if n.val == robot {
			starts = append(starts, n)
		}
		if n.val == shelter {
			ends = append(ends, n)
		}
	}
	log.Printf("Checking %d combinations", len(starts)*len(ends))
	paths := map[node][][]node{}
	for _, s := range starts {
		paths[s] = [][]node{}
		for _, e := range ends {
			for _, p := range bfsPaths(g, s, e) {
				paths[s] = append(paths[s], p)
			}
		}
		slices.SortFunc(paths[s], func(a, b []node) int {
			return cmp.Compare(len(a), len(b))
		})
	}
	for s, p := range paths {
		log.Printf("%d paths starting from %v: %v", len(p), s, p)
		shortest = append(shortest, p[0])
	}

	return shortest
}

func bfsPaths(g graph, start, end node) [][]node {
	out := [][]node{}
	paths := [][]node{[]node{start}}
	visited := []map[node]bool{map[node]bool{}}
	cur := []node{start}
	for {
		progress := false
		for i, n := range cur {
			if visited[i][n] {
				continue
			}

			visited[i][n] = true
			if n == end {
				out = append(out, paths[i])
				continue
			}

			open := []node{}
			for _, dest := range slices.SortedFunc(maps.Keys(g[n]), cmpNodes) {
				if !visited[i][dest] {
					open = append(open, dest)
				}
			}
			//log.Printf("Found %d open cells for path %d: %v", len(open), i, open)
			if len(open) == 0 {
				continue
			}
			progress = true
			paths[i] = append(paths[i], open[0])
			cur[i] = open[0]
			for _, dest := range open[1:] {
				cur = append(cur, dest)
				newPath := slices.Clone(paths[i][:len(paths[i])-1])
				newPath = append(newPath, dest)
				paths = append(paths, newPath)
				visited = append(visited, maps.Clone(visited[i]))
			}
		}
		if !progress {
			break
		}
	}
	return out
}

func buildGraph(grid *grids.TextGrid) graph {
	g := graph{}
	for x := 1; x < grid.Width()-1; x++ {
		for y := 1; y < grid.Height()-1; y++ {
			val := grid.GetVal(x, y)
			if val == crystal {
				continue
			}
			loc := vec.Vec2{x, y}
			n := node{loc, val}
			g[n] = map[node]bool{}
			for _, dir := range vec.Dirs2 {
				neigh := loc.Add(dir)
				neighVal := grid.GetVal(neigh.X(), neigh.Y())
				if neighVal != crystal {
					g[n][node{neigh, neighVal}] = true
				}
			}
		}
	}
	return g
}

func moveBots(in *grids.TextGrid, offset vec.Vec2) *grids.TextGrid {
	grid := in.Copy()
	for x := 1; x < grid.Width()-1; x++ {
		for y := 1; y < grid.Height()-1; y++ {
			val := grid.GetVal(x, y)
			if val != robot && val != shelteredBot {
				continue
			}
			loc := vec.Vec2{x, y}
			dest := loc.Add(offset)
			if destVal := grid.GetVal(dest.X(), dest.Y()); destVal != crystal {
				log.Printf("Moving %q at %v to %q at %v.", val, loc, destVal, dest)
				if val == robot && destVal == path {
					grid.SetVal(loc.X(), loc.Y(), path)
					grid.SetVal(dest.X(), dest.Y(), robot)
				} else if val == robot && destVal == shelter {
					grid.SetVal(loc.X(), loc.Y(), path)
					grid.SetVal(dest.X(), dest.Y(), shelteredBot)
				} else if val == shelteredBot && destVal == path {
					grid.SetVal(loc.X(), loc.Y(), shelter)
					grid.SetVal(dest.X(), dest.Y(), robot)
				} else {
					log.Fatalf("Unexpected source and dest: %q and %q", val, destVal)
				}
			}
		}
	}
	return grid
}

func parse(lines []string) []*grids.TextGrid {
	slices.Reverse(lines) // Bottom-left origin
	newGrid := true
	out := []*grids.TextGrid{}
	var grid *grids.TextGrid
	for _, line := range lines {
		if line == "" {
			newGrid = true
		} else {
			if newGrid {
				if grid != nil {
					out = append(out, grid)
				}
				grid = grids.NewTextGrid(len(line))
				newGrid = false
			}
			grid.AddRow(line)
		}
	}
	if grid != nil {
		out = append(out, grid)
	}
	slices.Reverse(out)
	return out
}

func cmpNodes(a, b node) int {
	yCmp := cmp.Compare(a.loc.Y(), b.loc.Y())
	if yCmp != 0 {
		return yCmp
	}
	xCmp := cmp.Compare(a.loc.X(), a.loc.Y())
	if xCmp != 0 {
		return xCmp
	}
	return cmp.Compare(a.val, b.val)
}
