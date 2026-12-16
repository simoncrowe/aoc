package main

import (
	"bufio"
	"image"
	"image/color"
	"image/png"
	"errors"
	"fmt"
	"iter"
	"log"
	"maps"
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

type vec2 [2]int
type Fact struct {
	subject string
	objects []string
	vectors []vec2
	prep    Preposition
}

func main() {
	file, err := os.Open("../input/07-test.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	iterFacts := parseFacts(scanner)
	allFacts := slices.Collect(iterFacts)
	log.Println("Facts: ", allFacts)
	graph := buildRelationGraph(allFacts)
	log.Println("Graph: ", graph)
	relatedFacts := getRelatedFacts(allFacts, graph, Shovel)
	positions := solvePositions(relatedFacts)
	shovelPos := positions[Shovel]
	fmt.Printf("Part 1: %d,%d\n", shovelPos[0], shovelPos[1])
	
	vec, cols := buildMatrix(allFacts)
	fmt.Println(cols)
	fmt.Println(vec)
	//fmt.Printf("Part 2: %d,%d\n", xPos[0], xPos[1])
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
	maxX, maxY := 0, 0
	for _, pos := range positions {
		if pos[0] > maxX {
			maxX = pos[0]
		}
		if pos[1] > maxY {
			maxY = pos[1]
		}
	}
	log.Println(maxX, maxY)
	grid := make([][]string, maxX + 1)
	for x := range maxX + 1 {
		grid[x] = make([]string, maxY + 1)
	}
	for name, pos := range positions {
		grid[pos[0]][pos[1]] = name
	}
	return grid
}


func parseInt(input string) int {
	result, err := strconv.Atoi(input)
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

// Build an x,y-augmented matrix for facts as a system of linear equations
// Outputs the matrix along with column names.
func buildMatrix(facts []Fact) ([][]int, map[string]int) {
	cols := map[string]int{}
	colNum := 0
	for _, fact := range facts {
		if _, ok := cols[fact.subject]; !ok {
			cols[fact.subject] = colNum
			colNum++
		}
	}
	colCount := len(cols) + 2  // Additional columns for x and y vectors
	xVecIdx := len(cols)
	yVecIdx := len(cols) + 1
	matrix := make([][]int, len(facts))
	for rowIdx, fact := range facts {
		matrix[rowIdx] = make([]int, colCount)
		switch len(fact.objects) {
		case 0:
			subIdx := cols[fact.subject]
			matrix[rowIdx][subIdx] = 1
			matrix[rowIdx][xVecIdx] = fact.vectors[0][0]
			matrix[rowIdx][yVecIdx] = fact.vectors[0][1]
		case 1:
			subIdx := cols[fact.subject]
			objIdx := cols[fact.objects[0]]
			matrix[rowIdx][subIdx] = 1
			matrix[rowIdx][objIdx] = -1	
			matrix[rowIdx][xVecIdx] = fact.vectors[0][0]
			matrix[rowIdx][yVecIdx] = fact.vectors[0][1]
		case 2:
			subIdx := cols[fact.subject]
			objAIdx := cols[fact.objects[0]]
			objBIdx := cols[fact.objects[1]]
			matrix[rowIdx][subIdx] = 2
			matrix[rowIdx][objAIdx] = -1
			matrix[rowIdx][objBIdx] = -1
		}
	}
	return matrix, cols
}
