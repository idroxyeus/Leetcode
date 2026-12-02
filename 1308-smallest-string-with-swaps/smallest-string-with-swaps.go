package main

import (
	"slices"
)

func smallestStringWithSwaps(s string, pairs [][]int) string {
	n := len(s)
	parent := make([]int, n)
	for i := range n {
		parent[i] = i
	}

	var find func(int) int
	find = func(x int) int {
		if parent[x] != x {
			parent[x] = find(parent[x])
		}
		return parent[x]
	}

	union := func(x, y int) {
		rootX, rootY := find(x), find(y)
		if rootX != rootY {
			parent[rootX] = rootY
		}
	}

	for _, p := range pairs {
		union(p[0], p[1])
	}

	groups := make(map[int][]byte)
	for i := range n {
		root := find(i)
		groups[root] = append(groups[root], s[i])
	}

	for _, chars := range groups {
		slices.Sort(chars)
	}

	res := make([]byte, n)
	pointers := make(map[int]int)
	for i := range n {
		root := find(i)
		res[i] = groups[root][pointers[root]]
		pointers[root]++
	}

	return string(res)
}
