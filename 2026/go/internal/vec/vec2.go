package vec

type Vec2 [2]int

var (
	Up2, Down2    = Vec2{0, 1}, Vec2{0, -1}
	Left2, Right2 = Vec2{-1, 0}, Vec2{1, 0}
	Dirs2         = [4]Vec2{Up2, Right2, Down2, Left2}
)

func (v Vec2) X() int           { return v[0] }
func (v Vec2) Y() int           { return v[1] }
func (a Vec2) Add(b Vec2) Vec2  { return Vec2{a[0] + b[0], a[1] + b[1]} }
func (a Vec2) Sub(b Vec2) Vec2  { return Vec2{a[0] - b[0], a[1] - b[1]} }
func (a Vec2) Scale(k int) Vec2 { return Vec2{a[0] * k, a[1] * k} }
func (a Vec2) Dot(b Vec2) int   { return a[0]*b[0] + a[1]*b[1] }
func (a Vec2) Cross(b Vec2) int { return a[0]*b[1] - a[1]*b[0] }

func (a Vec2) Manhattan() int { return abs(a[0]) + abs(a[1]) }

func (a Vec2) In(w, h int) bool {
	return a[0] >= 0 && a[0] < w && a[1] >= 0 && a[1] < h
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
