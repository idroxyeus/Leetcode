func longestSubarray(nums []int) int {
	n := len(nums)
	if n <= 2 {
		return n
	}

	// prevDp0: longest non-decreasing subarray ending at i-2 with 0 replacements
	// dp0:     longest non-decreasing subarray ending at i-1 with 0 replacements
	// dp1:     longest non-decreasing subarray ending at i-1 with <= 1 replacement (nums[i-1] unmodified)
	prevDp0, dp0, dp1 := 0, 1, 1
	ans := 1

	for i := 1; i < n; i++ {
		nextDp0 := 1
		if nums[i-1] <= nums[i] {
			nextDp0 = dp0 + 1
		}

		// Replace nums[i-1] with nums[i] (length 2), or extend dp1 if nums[i-1] <= nums[i]
		nextDp1 := 2
		if nums[i-1] <= nums[i] && dp1+1 > nextDp1 {
			nextDp1 = dp1 + 1
		}

		// Replace nums[i-1] to bridge the streak ending at i-2 (prevDp0) directly to nums[i]
		if i >= 2 && nums[i-2] <= nums[i] && prevDp0+2 > nextDp1 {
			nextDp1 = prevDp0 + 2
		}

		// Also consider replacing nums[i] itself (length dp0 + 1)
		if dp0+1 > ans {
			ans = dp0 + 1
		}
		if nextDp1 > ans {
			ans = nextDp1
		}

		prevDp0, dp0, dp1 = dp0, nextDp0, nextDp1
	}

	return ans
}
