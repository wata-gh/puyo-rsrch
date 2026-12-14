package main

import (
	"math/bits"
	"os"
	"strings"
)

type shape struct {
	cells     [6][6]int
	adj       [6]int
	solutions [][6]int
}

var shapes []shape

func load(n int) {
	data, err := os.ReadFile("shapes.txt")
	if err != nil {
		panic(err)
	}
	shapes = nil
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n")[:n] {
		f := strings.Fields(line)
		var s shape
		for x, col := range f[:6] {
			for y, c := range col {
				s.cells[x][y] = int(c - 'A' + 1)
			}
		}
		for i := 0; i < len(f[6]); i += 2 {
			a, b := f[6][i]-'A'+1, f[6][i+1]-'A'+1
			s.adj[a] |= 1 << b
			s.adj[b] |= 1 << a
		}
		var visit func(int, [6]int)
		visit = func(i int, c [6]int) {
			if i == 6 {
				s.solutions = append(s.solutions, c)
				return
			}
			for v := 1; v <= 4; v++ {
				if s.adj[i]&c[v] == 0 {
					d := c
					d[v] |= 1 << i
					visit(i+1, d)
				}
			}
		}
		visit(1, [6]int{})
		shapes = append(shapes, s)
	}
}

// Each color holds the set of labels already bound to it.
type candidate struct {
	id      int
	byColor [5]uint8
	bound   uint8
}

func (c *candidate) bind(s *shape, g, v int) bool {
	if g == 0 {
		return false
	}
	mask := uint8(1 << g)
	if c.bound&mask != 0 {
		return c.byColor[v]&mask != 0
	}
	if int(c.byColor[v])&s.adj[g] != 0 {
		return false
	}
	c.byColor[v] |= mask
	c.bound |= mask
	return true
}

type state struct {
	h        [6]int
	cs       [64]candidate
	n, split int
	path     string
}

func root() (s state) {
	s.n = len(shapes)
	for i := 0; i < s.n; i++ {
		s.cs[i].id = i
	}
	return
}

type move struct{ x, z, a, b int }

func (m move) code() string {
	return string([]byte{byte('0' + m.x), byte('0' + m.z), byte('0' + m.a), byte('0' + m.b)})
}

func (s *state) place(m move, t *state) bool {
	x, z := m.x, m.z
	y, w := s.h[x], s.h[z]
	if x == z {
		w++
	}
	if y >= 5 || w >= 5 {
		return false
	}
	t.n = 0
	for i := 0; i < s.n; i++ {
		c := s.cs[i]
		p := &shapes[c.id]
		if c.bind(p, p.cells[x][y], m.a) && c.bind(p, p.cells[z][w], m.b) {
			t.cs[t.n] = c
			t.n++
		}
	}
	if t.n == 0 {
		return false
	}
	t.h = s.h
	t.h[x]++
	t.h[z]++
	t.split = s.split
	if x != z && y != w {
		t.split++
	}
	return true
}

var moves [16][]move

func init() {
	for i := range moves {
		a, b := i/4+1, i%4+1
		for x := 0; x < 6; x++ {
			for z := x; z <= x+1 && z < 6; z++ {
				moves[i] = append(moves[i], move{x, z, a, b})
				if a != b {
					moves[i] = append(moves[i], move{x, z, b, a})
				}
			}
		}
	}
}

func region(x, y int) int {
	if x >= 3 {
		return 2
	}
	if x == 1 && y == 2 {
		return 4
	}
	return 1
}

type stats struct{ Nodes, Kept, Scored, Deep int }

func children(s *state, pair int, st *stats, fn func(*state, move) bool) {
	var t state
	for _, m := range moves[pair] {
		st.Nodes++
		if s.place(m, &t) && fn(&t, m) {
			return
		}
	}
}

// U is the union of draws. Exclusive counts necessary regions, even for
// horizontal placements crossing a boundary. A mixed draw has weight two.
func uptake(s *state, regions bool, st *stats) (u, exclusive int) {
	for a := 0; a < 4; a++ {
		for b := a; b < 4; b++ {
			common := 7
			ok := false
			children(s, 4*a+b, st, func(t *state, m move) bool {
				ok = true
				common &= region(m.x, s.h[m.x]) | region(m.z, t.h[m.z]-1)
				return !regions || common == 0
			})
			if ok {
				weight := 2
				if a == b {
					weight = 1
				}
				u += weight
				exclusive += weight * bits.OnesCount(uint(common))
			}
		}
	}
	return
}

// The second draw is revealed after committing to the first placement.
// The sum is in units of 1/256. At 16 there is no better response.
func exact(s *state, st *stats) int {
	st.Deep++
	sum := 0
	for a := 0; a < 4; a++ {
		for b := a; b < 4; b++ {
			best := 0
			children(s, 4*a+b, st, func(t *state, m move) bool {
				u, _ := uptake(t, false, st)
				best = max(best, u)
				return best == 16
			})
			sum += best
			if a != b {
				sum += best
			}
		}
	}
	return sum
}

func colorScore(s *state) (total, overlap int) {
	for i := 0; i < s.n; i++ {
		c := s.cs[i]
		p := &shapes[c.id]
		for _, sol := range p.solutions {
			ok := true
			for v := 1; v <= 4; v++ {
				if int(c.byColor[v])&^sol[v] != 0 {
					ok = false
					break
				}
			}
			if ok {
				total++
			}
		}
		var demand [5][3]int
		for x, col := range p.cells {
			for y := s.h[x]; y < 5 && col[y] != 0; y++ {
				r := 0
				if x >= 3 {
					r = 1
				} else if x == 1 && y == 2 {
					r = 2
				}
				for v := 1; v <= 4; v++ {
					if c.byColor[v]&(1<<col[y]) != 0 {
						demand[v][r]++
					}
				}
			}
		}
		for _, d := range demand {
			overlap += d[0]*d[1] + d[1]*d[2] + d[2]*d[0]
		}
	}
	return
}
