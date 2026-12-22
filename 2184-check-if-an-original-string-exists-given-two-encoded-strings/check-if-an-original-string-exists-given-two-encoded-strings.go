func possiblyEquals(s1 string, s2 string) bool {
    n, m := len(s1), len(s2)
    // diff ranges from -999 to 999, shifted by +1000 to fit in [0, 2000]
    visited := make([][][2001]bool, n+1)
    for i := range visited {
        visited[i] = make([][2001]bool, m+1)
    }

    isDigit := func(b byte) bool {
        return b >= '0' && b <= '9'
    }

    var dfs func(i, j, diff int) bool
    dfs = func(i, j, diff int) bool {
        if i == n && j == m {
            return diff == 0
        }
        if visited[i][j][diff+1000] {
            return false
        }
        visited[i][j][diff+1000] = true

        // 1. Expand digits in s1 if s1 is currently behind or tied (diff <= 0)
        if i < n && isDigit(s1[i]) {
            num := 0
            for k := i; k < n && isDigit(s1[k]); k++ {
                num = num*10 + int(s1[k]-'0')
                if dfs(k+1, j, diff+num) {
                    return true
                }
            }
            return false
        }

        // 2. Expand digits in s2 if s2 is currently behind or tied (diff >= 0)
        if j < m && isDigit(s2[j]) {
            num := 0
            for k := j; k < m && isDigit(s2[k]); k++ {
                num = num*10 + int(s2[k]-'0')
                if dfs(i, k+1, diff-num) {
                    return true
                }
            }
            return false
        }

        // 3. Consume a wildcard from s1's surplus against a literal in s2
        if diff > 0 && j < m {
            return dfs(i, j+1, diff-1)
        }

        // 4. Consume a wildcard from s2's surplus against a literal in s1
        if diff < 0 && i < n {
            return dfs(i+1, j, diff+1)
        }

        // 5. Match literal characters directly when diff == 0
        if diff == 0 && i < n && j < m && s1[i] == s2[j] {
            return dfs(i+1, j+1, 0)
        }

        return false
    }

    return dfs(0, 0, 0)
}
