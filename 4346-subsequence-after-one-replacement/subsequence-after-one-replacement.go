func canMakeSubsequence(s string, t string) bool {
	n, m := len(s), len(t)

	// pref[i]: minimum index in t where matching s[:i] finishes (or m+1 if impossible).
	pref := make([]int, n+1)
	pos := 0
	for i := 0; i < n; i++ {
		for pos < m && t[pos] != s[i] {
			pos++
		}
		if pos < m {
			pos++
			pref[i+1] = pos
		} else {
			pref[i+1] = m + 1
		}
	}

	// suf[i]: earliest index in t where matching s[i:] begins (or -1 if impossible).
	suf := make([]int, n+1)
	suf[n] = m
	pos = m - 1
	for i := n - 1; i >= 0; i-- {
		for pos >= 0 && t[pos] != s[i] {
			pos--
		}
		if pos >= 0 {
			suf[i] = pos
			pos--
		} else {
			suf[i] = -1
		}
	}

	// For each index i in s, check if s[:i] ends before s[i+1:] starts in t.
	for i := 0; i < n; i++ {
		if pref[i] < suf[i+1] {
			return true
		}
	}

	return false
}
