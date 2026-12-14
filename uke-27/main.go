package main

import (
	"fmt"
	"math/rand"
	"os"
	"runtime"
	"sort"
	"strconv"
	"time"
)

var methods = []string{"count", "one", "color", "exclusive", "region", "all", "tie"}

type entry struct {
	s          state
	u, fine, q int
}

func rank(es []entry, k int, method string, left int, st *stats, deadline time.Time) bool {
	less := func(i, j int) bool {
		a, b := &es[i], &es[j]
		if a.q != b.q {
			return a.q > b.q
		}
		if a.u != b.u {
			return a.u > b.u
		}
		if a.fine != b.fine {
			return a.fine > b.fine
		}
		if a.s.n != b.s.n {
			return a.s.n > b.s.n
		}
		return a.s.path < b.s.path
	}
	for i := range es {
		e := &es[i]
		st.Scored++
		if method == "count" {
			continue
		}
		reg := method == "region" || method == "exclusive"
		u, exclusive := uptake(&e.s, reg, st)
		e.u = u
		if method == "color" || reg {
			n, overlap := colorScore(&e.s)
			e.fine = n
			if reg {
				e.fine -= exclusive
				if method == "region" {
					e.fine -= overlap / e.s.n
				}
			}
		}
		if !deadline.IsZero() && time.Now().After(deadline) {
			return false
		}
	}
	sort.Slice(es, less)
	if left >= 2 && (method == "all" || method == "tie") {
		cutoff := es[k-1].u
		if method == "tie" && (k == len(es) || es[k].u != cutoff) {
			return true
		}
		for i := range es {
			e := &es[i]
			if method == "all" || e.u == cutoff {
				e.q = exact(&e.s, st)
				if !deadline.IsZero() && time.Now().After(deadline) {
					return false
				}
			}
		}
		if method == "tie" {
			// Keep the one-step ordering outside the boundary group.
			for i := range es {
				es[i].q += 257 * es[i].u
			}
		}
		sort.Slice(es, less)
	}
	return true
}

func expand(beam []state, pair int, st *stats) []entry {
	var es []entry
	for i := range beam {
		s := &beam[i]
		children(s, pair, st, func(t *state, m move) bool {
			t.path = s.path + m.code()
			es = append(es, entry{s: *t})
			return false
		})
	}
	return es
}

type result struct {
	ok, split int
	path      string
}

func search(start state, seq []int, k int, method string, st *stats, end time.Time) (result, bool) {
	beam := []state{start}
	full := true
	for i, pair := range seq {
		es := expand(beam, pair, st)
		if len(es) == 0 {
			return result{}, full
		}
		if i == len(seq)-1 {
			best := &es[0].s
			for j := range es {
				t := &es[j].s
				if t.split < best.split || t.split == best.split && t.path < best.path {
					best = t
				}
			}
			return result{1, best.split, best.path}, full
		}
		if len(es) > k {
			full = false
			if !rank(es, k, method, len(seq)-i-1, st, end) {
				return result{}, false
			}
			es = es[:k]
		}
		st.Kept += len(es)
		beam = make([]state, len(es))
		for j := range es {
			beam[j] = es[j].s
		}
		if !end.IsZero() && time.Now().After(end) {
			return result{}, false
		}
	}
	panic("empty")
}

func opening(train bool) state {
	s := root()
	ms := []move{{0, 1, 1, 1}, {2, 3, 2, 3}} // AABC
	if !train {
		ms = []move{{0, 0, 2, 1}, {1, 1, 2, 1}}
	} // ABAB
	for _, m := range ms {
		var t state
		if !s.place(m, &t) {
			panic("opening")
		}
		s = t
	}
	return s
}

func short(r *rand.Rand, n int) {
	load(8)
	for id := 0; id < n; {
		s := opening(false)
		var st stats
		for i := 0; i < 3; i++ {
			es := expand([]state{s}, r.Intn(16), &st)
			if len(es) == 0 {
				break
			}
			s = es[r.Intn(len(es))].s
		}
		if len(s.path) != 12 {
			continue
		}
		pair := r.Intn(16)
		es := expand([]state{s}, pair, &st)
		values := map[string]int{}
		best := 0
		for i := range es {
			e := &es[i]
			v := exact(&e.s, &st)
			best = max(best, v)
			values[e.s.path] = v
		}
		if best == 0 || len(es) <= 2 {
			continue
		}
		for _, method := range methods {
			xs := append([]entry(nil), es...)
			var m stats
			start := time.Now()
			rank(xs, 2, method, 2, &m, time.Time{})
			ns := time.Since(start).Nanoseconds()
			kept := 0
			for _, x := range xs[:min(2, len(xs))] {
				if values[x.s.path] == best {
					kept = 1
				}
			}
			fmt.Printf("%d,%s,%d,%s,%d,%d,%d,%d,%d,%d,%d,%s\n", id, s.path, pair, method, len(xs), best, values[xs[0].s.path], kept, m.Nodes, ns, st.Nodes, xs[0].s.path)
		}
		id++
	}
}

func main() {
	if len(os.Args) < 3 || (os.Args[1] != "short" && len(os.Args) != 4) {
		panic("usage: bench short N | bench train|test|oracle|possible N milliseconds")
	}
	n, err := strconv.Atoi(os.Args[2])
	if err != nil || n < 1 {
		panic("invalid sample count")
	}
	r := rand.New(rand.NewSource(27))
	if os.Args[1] == "short" {
		fmt.Println("id,prefix,pair,method,choices,best,selected,kept,nodes,ns,oracle_work,path")
		short(r, n)
		return
	}
	load(64)
	train := os.Args[1] == "train"
	if train {
		r.Seed(28)
	}
	start := opening(train)
	ms, err := strconv.Atoi(os.Args[3])
	if err != nil || ms < 0 {
		panic("invalid time limit")
	}
	mode := os.Args[1]
	if mode != "oracle" && mode != "train" && mode != "test" && mode != "possible" {
		panic("unknown mode")
	}
	if mode == "possible" {
		r.Seed(29)
	}
	if mode == "oracle" {
		methods = []string{"oracle"}
	}
	fmt.Println("id,sequence,method,budget_ms,width,success,split,kept,nodes,scored,deep,ns,bytes,path")
	for id := 0; id < n; id++ {
		seq := make([]int, 6)
		str := "1123"
		if !train {
			str = "1212"
		}
		for j := range seq {
			p := r.Intn(16)
			seq[j] = p
			str += fmt.Sprintf("%d%d", p/4+1, p%4+1)
		}
		if mode == "possible" {
			// Use a different random stream and filter before the timed block.
			out, _ := search(start, seq, 1<<30, "oracle", &stats{}, time.Time{})
			if out.ok == 0 {
				id--
				continue
			}
		}
		for j := range methods {
			method := methods[(id+j)%len(methods)]
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			var st stats
			var best result
			now := time.Now()
			var end time.Time
			k := 4
			if method == "oracle" {
				k = 1 << 30
			}
			if ms > 0 {
				end = now.Add(time.Duration(ms) * time.Millisecond)
				k = 1
			}
			for {
				out, full := search(start, seq, k, method, &st, end)
				if ms > 0 && time.Now().After(end) {
					break
				}
				if out.ok == 1 && (best.ok == 0 || out.split < best.split) {
					best = out
				}
				if ms == 0 || full || best.ok == 1 && best.split == 0 {
					break
				}
				k *= 2
			}
			ns := time.Since(now).Nanoseconds()
			runtime.ReadMemStats(&b)
			fmt.Printf("%d,%s,%s,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%s\n", id, str, method, ms, k, best.ok, best.split, st.Kept, st.Nodes, st.Scored, st.Deep, ns, b.TotalAlloc-a.TotalAlloc, best.path)
		}
	}
}
