package main

import (
	"bufio"
	"fmt"
	"iter"
	"log"
	"maps"
	"os"
	"slices"

	"github.com/simoncrowe/aoc/2026/go/internal/combos"
	"github.com/simoncrowe/aoc/2026/go/internal/grids"
	"github.com/simoncrowe/aoc/2026/go/internal/union_find"
	"github.com/simoncrowe/aoc/2026/go/internal/vec"
)

const (
	Obstructed string = "#"
	Damaged    string = "."
	Vertical   string = "|"
	Horizontal string = "-"
	DownRight  string = "F"
	DownLeft   string = "7"
	UpRight    string = "L"
	UpLeft     string = "J"
)

var char2cost = map[string]int{
	Vertical:   2,
	Horizontal: 3,
	DownRight:  5,
	DownLeft:   7,
	UpRight:    11,
	UpLeft:     13,
}

type Flow struct{ a, b vec.Vec2 }

// Clockwise order to match vec.Dirs2
var char2flow = map[string]Flow{
	Vertical:   Flow{vec.Up2, vec.Down2},
	Horizontal: Flow{vec.Right2, vec.Left2},
	UpRight:    Flow{vec.Up2, vec.Right2},
	DownRight:  Flow{vec.Right2, vec.Down2},
	DownLeft:   Flow{vec.Down2, vec.Left2},
	UpLeft:     Flow{vec.Up2, vec.Left2},
}
var flow2char = map[Flow]string{
	Flow{vec.Up2, vec.Down2}:    Vertical,
	Flow{vec.Right2, vec.Left2}: Horizontal,
	Flow{vec.Up2, vec.Right2}:   UpRight,
	Flow{vec.Right2, vec.Down2}: DownRight,
	Flow{vec.Down2, vec.Left2}:  DownLeft,
	Flow{vec.Up2, vec.Left2}:    UpLeft,
}

func main() {
	file, err := os.Open("../input/09.txt")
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
	slices.Reverse(lines)
	grid := grids.NewTextGrid(len(lines[0]))
	for _, line := range lines {
		grid.AddRow(line)
	}

	repair(grid)
	duration := getPrintDuration(grid)
	fmt.Println("Part 1 answer:", duration)

	fullyRepair(grid)
	fullDuration := getPrintDuration(grid)
	fmt.Println("Part 2 answer:", fullDuration)
}

func fullyRepair(grid *grids.TextGrid) {
	grid.Print()

	flatten := func(x, y int) int {
		return y*grid.Width() + x
	}
	cellCount := grid.Width() * grid.Height()
	uf := union_find.NewWeightedQuickUnionPathComp(cellCount)

	unreachable := 0
	for x := range grid.Width() {
		for y := range grid.Height() {
			val := grid.GetVal(x, y)
			if val == Obstructed {
				unreachable += 1
			}
			if flow, ok := char2flow[val]; ok {
				loc := vec.Vec2{x, y}
				id := flatten(x, y)
				aLoc := loc.Add(flow.a)
				idA := flatten(aLoc.X(), aLoc.Y())
				uf.Union(id, idA)
				bLoc := loc.Add(flow.b)
				idB := flatten(bLoc.X(), bLoc.Y())
				uf.Union(id, idB)
			}
		}
	}

	for {
		fixed := 0
		for x := range grid.Width() {
			for y := range grid.Height() {
				id := flatten(x, y)
				val := grid.GetVal(x, y)
				if val != Damaged {
					continue
				}

				dirs := slices.Collect(iterDirs(grid, vec.Vec2{x, y}, []string{Damaged}))
				log.Printf("Open dirs for %d,%d: %v", x, y, dirs)

				if len(dirs) != 2 {
					allDirs := slices.Collect(iterDirs(grid, vec.Vec2{x, y}, []string{}))
					log.Printf("Open dirs INCLUDING DAMAGED for %d,%d: %v", x, y, allDirs)

					connected := map[vec.Vec2]bool{}
					for _, dir := range dirs {
						connected[dir] = true
					}

					noCycle := []vec.Vec2{}
					for _, dir := range allDirs {
						dest := vec.Vec2{x, y}.Add(dir)
						destId := flatten(dest.X(), dest.Y())
						if connected[dir] || uf.Find(id) != uf.Find(destId) || (uf.Count()-unreachable) == 1 {
							noCycle = append(noCycle, dir)
						} else {
							log.Printf("Direction %v rejected as it causes a cycle. Component count: %d.", dir, uf.Count()-unreachable)
						}
					}
					dirs = noCycle
				}

				if len(dirs) != 2 {
					continue
				}

				a, b := dirs[0], dirs[1]
				flow := Flow{a, b}
				if char, ok := flow2char[flow]; ok {
					log.Printf("Set %d,%d to %q", x, y, char)
					grid.SetVal(x, y, char)
					loc := vec.Vec2{x, y}
					aLoc := loc.Add(flow.a)
					idA := flatten(aLoc.X(), aLoc.Y())
					uf.Union(id, idA)
					bLoc := loc.Add(flow.b)
					idB := flatten(bLoc.X(), bLoc.Y())
					uf.Union(id, idB)
					fixed += 1
				}
			}
		}

		grid.Print()
		log.Printf("Reachable component count: %d", uf.Count()-unreachable)
		if fixed == 0 {
			break
		}
	}
}

func repair(grid *grids.TextGrid) {
	grid.Print()

	for {
		fixed := 0
		for x := range grid.Width() {
			for y := range grid.Height() {
				val := grid.GetVal(x, y)
				if val != Damaged {
					continue
				}
				// Try only matching intact traces
				dirs := slices.Collect(iterDirs(grid, vec.Vec2{x, y}, []string{Damaged}))
				log.Printf("Open dirs for %d,%d: %v", x, y, dirs)
				if len(dirs) != 2 {
					// Fall back on also matching damaged traces
					dirs = slices.Collect(iterDirs(grid, vec.Vec2{x, y}, []string{}))
				}
				if len(dirs) != 2 {
					continue
				}
				a, b := dirs[0], dirs[1]
				flow := Flow{a, b}
				if char, ok := flow2char[flow]; ok {
					log.Printf("Set %d,%d to %q", x, y, char)
					grid.SetVal(x, y, char)
					fixed += 1
				}
			}
		}

		grid.Print()

		if fixed == 0 {
			break
		}
	}
}
func buildConnected(grid *grids.TextGrid) *grids.TextGrid {
	var startLoc vec.Vec2
	for x := range grid.Width() {
		loc := vec.Vec2{x, 0}
		dirs := slices.Collect(iterDirs(grid, loc, []string{Damaged}))
		if len(dirs) > 0 {
			startLoc = loc
			break
		}
	}
	log.Printf("Picked starting location: %v", startLoc)

	reachable := 0
	for x := range grid.Width() {
		for y := range grid.Height() {
			if grid.GetVal(x, y) != Obstructed {
				reachable += 1
			}
		}
	}
	log.Printf("Found %d reachable tiles in the %dx%d grid.", reachable, grid.Width(), grid.Height())

	grids := []*grids.TextGrid{grid.Copy()}
	locs := []vec.Vec2{startLoc}
	active := map[int]bool{0: true}
	visited := []map[vec.Vec2]bool{map[vec.Vec2]bool{}}

	for {
		// Avoid iterating while mutating active map
		for _, i := range slices.Collect(maps.Keys(active)) {
			g, loc := grids[i], locs[i]
			visited[i][loc] = true
			newLocs := []vec.Vec2{}
			openDirs := slices.Collect(iterDirs(g, loc, []string{}))
			log.Printf("Open directions for path %d at %v: %v", i, loc, openDirs)

			val := g.GetVal(loc.X(), loc.Y())

			// Ensure that flows are followed
			allowed := map[vec.Vec2]bool{}
			if flow, ok := char2flow[val]; ok {
				allowed[flow.a] = true
				allowed[flow.b] = true
			} else {
				for _, dir := range vec.Dirs2 {
					allowed[dir] = true
				}
			}

			for _, dir := range openDirs {
				newLoc := loc.Add(dir)
				if !visited[i][newLoc] && allowed[dir] {
					newLocs = append(newLocs, newLoc)
				}
			}

			log.Printf("New locations for path %d at %v: %v", i, loc, newLocs)
			if len(newLocs) == 0 {
				// Found the fully connected grid?
				if len(visited[i]) == reachable {
					return g
				} else {
					active[i] = false
					continue
				}
			}

			if val == Damaged {
				if len(openDirs) < 2 {
					active[i] = false
					continue
				}
				chars := getLegalChars(openDirs, loc, g)
				if len(chars) == 0 {
					log.Printf("Found NO possible chars for path %d at %d,%d", i, loc.X(), loc.Y())
					active[i] = false
					continue
				}
				log.Printf("Found possible chars for path %d at %d,%d: %v", i, loc.X(), loc.Y(), chars)
				g.SetVal(loc.X(), loc.Y(), chars[0])
				for _, char := range chars[1:] {
					newGrid := g.Copy()
					newGrid.SetVal(loc.X(), loc.Y(), char)
					active[len(grids)] = true
					grids = append(grids, newGrid)
					locs = append(locs, loc)
					visited = append(visited, maps.Clone(visited[i]))
				}

			} else {
				// Already fixed/resolved tiles
				locs[i] = newLocs[0]
				log.Printf("Setting new location for path %d: %v", i, newLocs[0])
				for _, newLoc := range newLocs[1:] {
					newGrid := g.Copy()
					idx := len(grids)
					grids = append(grids, newGrid)
					locs = append(locs, newLoc)
					visited = append(visited, maps.Clone(visited[i]))
					active[idx] = true
					log.Printf("Added new path %d from %d with location: %v", idx, i, newLoc)
				}
			}
		}
	}
	return grid
}

func iterDirs(grid *grids.TextGrid, loc vec.Vec2, mask []string) iter.Seq[vec.Vec2] {
	return func(yield func(vec.Vec2) bool) {
		for _, dir := range vec.Dirs2 {
			if isOpen(grid, loc, dir, mask) {
				if !yield(dir) {
					return
				}
			}
		}
	}
}

func isOpen(grid *grids.TextGrid, loc, offset vec.Vec2, mask []string) bool {
	dest := loc.Add(offset)
	if !grid.InBounds(dest.X(), dest.Y()) {
		return false
	}
	destVal := grid.GetVal(dest.X(), dest.Y())
	for _, excluded := range mask {
		if destVal == excluded {
			return false
		}
	}
	if destVal == Obstructed {
		return false
	} else if destVal == Damaged {
		return true
	}
	if destFlow, ok := char2flow[destVal]; ok {
		return flowFits(destFlow, offset)
	} else {
		log.Printf("No flow found for char: %q", destVal)
	}
	return false
}

func flowFits(destFlow Flow, ingress vec.Vec2) bool {
	if destFlow.a.Add(ingress) == (vec.Vec2{}) {
		//log.Printf("%v of flow %q fits offset %v", destFlow.a, destVal, offset)
		return true
	} else if destFlow.b.Add(ingress) == (vec.Vec2{}) {
		//log.Printf("%v of flow %q fits offset %v", destFlow.b, destVal, offset)
		return true
	}
	return false
}

func getLegalChars(openDirs []vec.Vec2, loc vec.Vec2, grid *grids.TextGrid) []string {
	inflow := map[vec.Vec2]bool{}
	damaged := map[vec.Vec2]bool{}
	for _, dir := range vec.Dirs2 {
		neighbour := loc.Add(dir)
		if !grid.InBounds(neighbour.X(), neighbour.Y()) {
			continue
		}
		neighbourVal := grid.GetVal(neighbour.X(), neighbour.Y())
		if neighbourVal == Damaged {
			damaged[dir] = true
			continue
		}
		if neighbourFlow, ok := char2flow[neighbourVal]; ok {
			if neighbourFlow.a.Add(dir) == (vec.Vec2{}) || neighbourFlow.b.Add(dir) == (vec.Vec2{}) {
				inflow[dir] = true
			}
		}
	}
	chars := []string{}
	for pair := range combos.Product(openDirs, 2) {
		flow := Flow{pair[0], pair[1]}
		if char, ok := flow2char[flow]; ok {
			inflowMatch := 0
			if inflow[flow.a] {
				inflowMatch++
			}
			if inflow[flow.b] {
				inflowMatch++
			}
			if inflowMatch != len(inflow) {
				continue
			}
			if (inflow[flow.a] || damaged[flow.a]) && (inflow[flow.b] || damaged[flow.b]) {
				chars = append(chars, char)
			}
		}
	}
	return chars
}

func getPrintDuration(grid *grids.TextGrid) int {
	sum := 0
	for x := range grid.Width() {
		for y := range grid.Height() {
			val := grid.GetVal(x, y)
			if baseDur, ok := char2cost[val]; ok {
				factor := 1 + (x * 1000) + (grid.Height() - y - 1)
				sum += baseDur * factor
			}
		}
	}
	return sum
}
