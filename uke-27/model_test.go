package main

import (
	"testing"
	"time"
)

func TestShapes(t *testing.T) {
	load(64)
	for i, s := range shapes {
		var freq [6]int
		for _, col := range s.cells {
			for _, g := range col {
				freq[g]++
			}
		}
		if freq != [6]int{20, 3, 4, 4, 4, 1} || len(s.solutions) == 0 {
			t.Fatal(i, freq)
		}
	}
	for _, train := range []bool{true, false} {
		s := opening(train)
		if s.n == 0 {
			t.Fatal(train)
		}
	}
}

// Independently count all ordered draws, including the two orders of a mixed pair.
// Only the first draw is known when the second placement is chosen.
func TestExpectimax(t *testing.T) {
	load(8)
	s := opening(false)
	for _, m := range []move{{2, 3, 1, 1}, {4, 4, 1, 3}, {3, 3, 3, 2}, {0, 1, 1, 2}} {
		var next state
		if !s.place(m, &next) {
			t.Fatal(m)
		}
		s = next
	}
	sum := 0
	for _, first := range moves {
		best := 0
		for _, m := range first {
			var next state
			if !s.place(m, &next) {
				continue
			}
			n := 0
			for _, second := range moves {
				for _, z := range second {
					var last state
					if next.place(z, &last) {
						n++
						break
					}
				}
			}
			best = max(best, n)
		}
		sum += best
	}
	if got := exact(&s, &stats{}); got != sum || got != 4 {
		t.Fatal(got, sum)
	}
}
func TestReplay(t *testing.T) {
	load(64)
	seq := []int{1, 8, 4, 8, 2, 10}
	for method, want := range map[string]int{"count": 0, "tie": 1, "all": 1} {
		out, _ := search(opening(false), seq, 4, method, &stats{}, time.Time{})
		if out.ok != want {
			t.Fatal(method, out)
		}
	}
}

func TestCutoff(t *testing.T) {
	load(64)
	beam := []state{opening(false)}
	path := "221222130112451334134433"
	st := stats{}
	for i, p := range []int{1, 8, 4, 8, 2} {
		es := expand(beam, p, &st)
		rank(es, 4, "count", 5-i, &st, time.Time{})
		for j, e := range es {
			if e.s.path == path[:4*(i+1)] {
				t.Logf("turn %d rank %d/%d shapes %d cutoff %d", i+3, j+1, len(es), e.s.n, es[3].s.n)
				if j >= 4 {
					return
				}
			}
		}
		beam = nil
		for _, e := range es[:4] {
			beam = append(beam, e.s)
		}
	}
	t.Fatal("path survived")
}
