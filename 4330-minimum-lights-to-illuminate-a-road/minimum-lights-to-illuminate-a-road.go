package main

func minLights(lights []int) int {
	n := len(lights)
	diff := make([]int, n)

	for i, v := range lights {
		if v > 0 {
			l := max(0, i-v)
			r := min(n-1, i+v)
			diff[l]++
			if r+1 < n {
				diff[r+1]--
			}
		}
	}

	cov := 0
	dark := 0
	ans := 0

	for _, d := range diff {
		cov += d
		if cov == 0 {
			dark++
		} else {
			ans += (dark + 2) / 3
			dark = 0
		}
	}

	ans += (dark + 2) / 3
	return ans
}
