// Package day01
package day01

import (
	"slices"
	"strconv"
	"strings"
)

// PartOne multiplies the three most frequent numbers.
func PartOne(input string) any {
	counts := parse(input)
	slices.SortStableFunc(counts, func(a, b count) int { return b.n - a.n })
	return product(counts[:3])
}

// PartTwo multiplies the three least frequent numbers.
func PartTwo(input string) any {
	counts := parse(input)
	slices.SortStableFunc(counts, func(a, b count) int { return a.n - b.n })
	return product(counts[:3])
}

type count struct{ id, n int }

func parse(input string) []count {
	freq := map[int]int{}
	for line := range strings.Lines(input) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		id, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}
		freq[id]++
	}
	counts := make([]count, 0, len(freq))
	for id, n := range freq {
		counts = append(counts, count{id, n})
	}
	// Map order is random in Go: sort by id so ties always break the same way.
	slices.SortFunc(counts, func(a, b count) int { return a.id - b.id })
	return counts
}

func product(cs []count) int {
	p := 1
	for _, c := range cs {
		p *= c.id
	}
	return p
}
