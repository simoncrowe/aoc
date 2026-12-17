package main

import (
	"bufio"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"iter"
	"log"
	"maps"
	"math/big"
	"os"
	"regexp"
	"slices"
	"strconv"
)

const Shovel = "SHOVEL"

type Preposition string

const (
	at      Preposition = "at"
	from    Preposition = "from"
	between Preposition = "between"
)

type vec2 [2]int64
type Fact struct {
	subject string
	objects []string
	vectors []vec2
	prep    Preposition
}

func main() {
	file, err := os.Open("../input/07.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	iterFacts := parseFacts(scanner)
	allFacts := slices.Collect(iterFacts)
	graph := buildRelationGraph(allFacts)
	relatedFacts := getRelatedFacts(allFacts, graph, Shovel)
	positions := solvePositions(relatedFacts)
	shovelPos := positions[Shovel]
	fmt.Printf("Part 1: %d,%d\n", shovelPos[0], shovelPos[1])

	mat := buildMatrix(allFacts)
	solved := solve(mat)
	fmt.Printf("Part 2: %d,%d\n", solved["X"][0], solved["X"][1])
}

func parseFacts(lines *bufio.Scanner) iter.Seq[Fact] {
	return func(yield func(Fact) bool) {
		var fact Fact
		atPattern := regexp.MustCompile(`([A-Z]+) is at ([0-9]+),([0-9]+)`)
		fromPattern := regexp.MustCompile(`([A-Z]+) is ([+-])([0-9]+),([+-])([0-9]+) from ([A-Z]+)`)
		betweenPattern := regexp.MustCompile(`([A-Z]+) is between ([A-Z]+) and ([A-Z]+)`)
		for lines.Scan() {
			line := lines.Text()
			atMatch := atPattern.FindStringSubmatch(line)
			fromMatch := fromPattern.FindStringSubmatch(line)
			betweenMatch := betweenPattern.FindStringSubmatch(line)
			if len(atMatch) == 4 {
				subject := atMatch[1]
				pos := vec2{parseInt(atMatch[2]), parseInt(atMatch[3])}
				fact = Fact{
					subject: subject,
					prep:    at,
					objects: []string{},
					vectors: []vec2{pos},
				}
			} else if len(fromMatch) == 7 {
				subject := fromMatch[1]
				xSign := fromMatch[2]
				xVal := parseInt(fromMatch[3])
				if xSign == "-" {
					xVal = -xVal
				}
				ySign := fromMatch[4]
				yVal := parseInt(fromMatch[5])
				if ySign == "-" {
					yVal = -yVal
				}
				object := fromMatch[6]
				fact = Fact{
					subject: subject,
					vectors: []vec2{vec2{xVal, yVal}},
					prep:    from,
					objects: []string{object},
				}
			} else if len(betweenMatch) == 4 {
				subject := betweenMatch[1]
				objectA := betweenMatch[2]
				objectB := betweenMatch[3]
				fact = Fact{
					subject: subject,
					prep:    between,
					objects: []string{objectA, objectB},
					vectors: []vec2{},
				}
			} else {
				log.Printf("Parser did not match line %q.", line)
				continue
			}
			if !yield(fact) {
				return
			}
		}
	}
}

func buildRelationGraph(facts []Fact) map[string][]string {
	graph := map[string][]string{}
	for _, fact := range facts {
		switch fact.prep {
		case from:
			graph[fact.subject] = append(graph[fact.subject], fact.objects[0])
		case between:
			graph[fact.subject] = append(graph[fact.subject], fact.objects[0])
			graph[fact.subject] = append(graph[fact.subject], fact.objects[1])
		}
	}
	return graph
}

func getRelatedFacts(facts []Fact, graph map[string][]string, subject string) []Fact {
	visited := map[string]bool{}
	inScope := map[string]bool{subject: true}
	for len(inScope) > 0 {
		log.Println("BFS; nodes in scope:", inScope)
		for _, name := range slices.Collect(maps.Keys(inScope)) {
			visited[name] = true
			delete(inScope, name)
			for _, related := range graph[name] {
				if !visited[related] {
					inScope[related] = true
				}
			}
		}
	}
	related := []Fact{}
	for _, fact := range facts {
		if visited[fact.subject] {
			related = append(related, fact)
		}
	}
	return related
}

func getReachableFacts(facts []Fact, graph map[string][]string) []Fact {
	reachable := []Fact{}
	for _, fact := range facts {
		if fact.prep == at || len(graph[fact.subject]) > 0 {
			reachable = append(reachable, fact)
		}
	}
	return reachable
}

func solvePositions(facts []Fact) map[string]vec2 {
	positions := map[string]vec2{}
	for progress := true; progress; {
		progress = false
		for _, fact := range facts {
			if _, hasPos := positions[fact.subject]; hasPos {
				continue
			}
			log.Println("Checking fact", fact)
			switch fact.prep {
			case at:
				positions[fact.subject] = fact.vectors[0]
			case from:
				objPos, objHasPos := positions[fact.objects[0]]
				if !objHasPos {
					continue
				}
				offset := fact.vectors[0]
				positions[fact.subject] = vec2{objPos[0] + offset[0], objPos[1] + offset[1]}
			case between:
				a := fact.objects[0]
				b := fact.objects[1]
				posA, hasPosA := positions[a]
				posB, hasPosB := positions[b]
				if !(hasPosA && hasPosB) {
					continue
				}
				midX := posA[0] + ((posB[0] - posA[0]) / 2)
				midY := posA[1] + ((posB[1] - posA[1]) / 2)
				positions[fact.subject] = vec2{midX, midY}
			}
			progress = true
		}
	}
	return positions
}

func buildGrid(positions map[string]vec2) [][]string {
	var maxX int64
	var maxY int64
	maxX, maxY = 0, 0
	for _, pos := range positions {
		if pos[0] > maxX {
			maxX = pos[0]
		}
		if pos[1] > maxY {
			maxY = pos[1]
		}
	}
	log.Println(maxX, maxY)
	grid := make([][]string, maxX+1)
	for x := range maxX + 1 {
		grid[x] = make([]string, maxY+1)
	}
	for name, pos := range positions {
		grid[pos[0]][pos[1]] = name
	}
	return grid
}

func parseInt(input string) int64 {
	result, err := strconv.ParseInt(input, 10, 64)
	if err != nil {
		log.Fatal(err)
	}
	return result
}

var ErrEmptyGrid = errors.New("gridimage: grid has no non-empty cells")

func WriteGridPNG(grid [][]string, path string) error {
	// Find the bounding box of non-empty cells.
	minX, minY := int(^uint(0)>>1), int(^uint(0)>>1)
	maxX, maxY := -1, -1
	for y, row := range grid {
		for x, cell := range row {
			if cell == "" {
				continue
			}
			minX = min(minX, x)
			maxX = max(maxX, x)
			minY = min(minY, y)
			maxY = max(maxY, y)
		}
	}
	if maxX < 0 {
		return ErrEmptyGrid
	}

	w, h := maxX-minX+1, maxY-minY+1

	palette := color.Palette{color.Black, color.White}
	img := image.NewPaletted(image.Rect(0, 0, w, h), palette)

	for y := minY; y <= maxY; y++ {
		row := grid[y]
		for x := minX; x <= maxX && x < len(row); x++ {
			if row[x] != "" {
				img.SetColorIndex(x-minX, y-minY, 1)
			}
		}
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

const (
	xKey string = "rhsX"
	yKey string = "rhsY"
)

// Build a sparse x,y-augmented matrix for facts as a system of linear equations
func buildMatrix(facts []Fact) []map[string]*big.Rat {
	mat := make([]map[string]*big.Rat, len(facts))
	for rowIdx, fact := range facts {
		row := map[string]*big.Rat{}
		switch len(fact.objects) {
		case 0:
			row[fact.subject] = big.NewRat(1, 1)
			row[xKey] = big.NewRat(fact.vectors[0][0], 1)
			row[yKey] = big.NewRat(fact.vectors[0][1], 1)
		case 1:
			row[fact.subject] = big.NewRat(1, 1)
			row[fact.objects[0]] = big.NewRat(-1, 1)
			row[xKey] = big.NewRat(fact.vectors[0][0], 1)
			row[yKey] = big.NewRat(fact.vectors[0][1], 1)
		case 2:
			row[fact.subject] = big.NewRat(2, 1)
			row[fact.objects[0]] = big.NewRat(-1, 1)
			row[fact.objects[1]] = big.NewRat(-1, 1)
		}
		mat[rowIdx] = row
	}
	return mat
}

func solve(mat []map[string]*big.Rat) map[string]vec2 {
	solved := map[string]vec2{}
	cols := map[string]bool{}
	for _, row := range mat {
		for key := range maps.Keys(row) {
			if !cols[key] && key != xKey && key != yKey {
				cols[key] = true
			}
		}
	}
	usedRows := map[int]bool{}
	for col := range maps.Keys(cols) {
		var pivotRowIdx int
		rawPivotVal := &big.Rat{}
		for i, row := range mat {
			if colVal, ok := row[col]; ok {
				absPivotVal := new(big.Rat).Abs(rawPivotVal)
				absColVal := new(big.Rat).Abs(colVal)
				if !usedRows[i] && absColVal.Cmp(absPivotVal) > 0 {
					rawPivotVal = colVal
					pivotRowIdx = i
					break
				}
			}
		}
		absPivotVal := new(big.Rat).Abs(rawPivotVal)
		if absPivotVal.Cmp(big.NewRat(0, 1)) < 1 {
			// col is a free variable, has no pivot
			continue
		}
		usedRows[pivotRowIdx] = true
		pivotRow := mat[pivotRowIdx]
		// Normalise pivot to 1
		for k, v := range pivotRow {
			norm := new(big.Rat).Quo(v, rawPivotVal)
			pivotRow[k] = norm
		}
		// Eliminate col in other rows
		for i, row := range mat {
			if i == pivotRowIdx {
				continue
			}
			if colVal, ok := row[col]; ok {
				for key, pivVal := range pivotRow {
					sub := new(big.Rat).Mul(colVal, pivVal)
					var val *big.Rat
					if v, ok := row[key]; ok {
						val = new(big.Rat).Sub(v, sub)
					} else {
						val = new(big.Rat).Sub(big.NewRat(0, 1), sub)
					}
					if val.Cmp(big.NewRat(0, 1)) == 0 {
						delete(row, key)
					} else {
						row[key] = val
					}
				}
			}
		}
	}
	for _, row := range mat {
		if len(row) != 3 {
			continue
		}
		var x, y int64
		var col string
		for k, v := range row {
			switch k {
			case xKey:
				x = v.Num().Int64() / v.Denom().Int64()
			case yKey:
				y = v.Num().Int64() / v.Denom().Int64()
			default:
				col = k
			}
			solved[col] = vec2{x, y}
		}
	}
	return solved
}
