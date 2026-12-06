package main

func validArrangement(pairs [][]int) [][]int {
	graph := make(map[int][]int)
	outDeg := make(map[int]int)
	inDeg := make(map[int]int)

	for _, p := range pairs {
		u, v := p[0], p[1]
		graph[u] = append(graph[u], v)
		outDeg[u]++
		inDeg[v]++
	}

	start := pairs[0][0]
	for u, deg := range outDeg {
		if deg-inDeg[u] == 1 {
			start = u
			break
		}
	}

	ans := make([][]int, 0, len(pairs))

	var dfs func(u int)
	dfs = func(u int) {
		for len(graph[u]) > 0 {
			n := len(graph[u]) - 1
			v := graph[u][n]
			graph[u] = graph[u][:n]
			dfs(v)
			ans = append(ans, []int{u, v})
		}
	}

	dfs(start)

	for i, j := 0, len(ans)-1; i < j; i, j = i+1, j-1 {
		ans[i], ans[j] = ans[j], ans[i]
	}

	return ans
}
