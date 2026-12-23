func appealSum(s string) int64 {
	var ans, cur int64
	lastPos := [26]int{}
	for i := range lastPos {
		lastPos[i] = -1
	}

	for i := 0; i < len(s); i++ {
		c := s[i] - 'a'
		cur += int64(i - lastPos[c])
		ans += cur
		lastPos[c] = i
	}

	return ans
}
