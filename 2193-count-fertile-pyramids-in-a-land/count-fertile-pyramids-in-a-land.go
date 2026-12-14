func countPyramids(grid [][]int) int {
	m, n := len(grid), len(grid[0])
	if m < 2 || n < 3 {
		return 0
	}

	// Copy grid so we don't mutate the caller's slice
	dp := make([][]int, m)
	for i := range grid {
		dp[i] = append([]int(nil), grid[i]...)
	}

	countDown := func(g [][]int) int {
		total := 0
		for i := m - 2; i >= 0; i-- {
			for j := 1; j < n-1; j++ {
				if g[i][j] == 1 {
					below := min3(g[i+1][j-1], g[i+1][j], g[i+1][j+1])
					g[i][j] = below + 1
					if g[i][j] > 1 {
						total += g[i][j] - 1
					}
				}
			}
		}
		return total
	}

	ans := countDown(dp)

	// Reverse rows to count inverse pyramids using the same downward logic
	for l, r := 0, m-1; l < r; l, r = l+1, r-1 {
		dp[l], dp[r] = dp[r], dp[l]
	}
	for i := range grid {
		for j := range grid[i] {
			dp[i][j] = grid[m-1-i][j]
		}
	}

	ans += countDown(dp)
	return ans
}

func min3(a, b, c int) int {
	if b < a {
		a = b
	}
	if c < a {
		a = c
	}
	return a
}
