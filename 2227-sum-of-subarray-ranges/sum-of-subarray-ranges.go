func subArrayRanges(nums []int) int64 {
	n := len(nums)
	var ans int64 = 0

	// 1. Subtract sum of minimums across all subarrays
	stack := []int{}
	for i := 0; i <= n; i++ {
		for len(stack) > 0 && (i == n || nums[stack[len(stack)-1]] >= nums[i]) {
			mid := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			left := -1
			if len(stack) > 0 {
				left = stack[len(stack)-1]
			}
			ans -= int64(nums[mid]) * int64(mid-left) * int64(i-mid)
		}
		stack = append(stack, i)
	}

	// 2. Add sum of maximums across all subarrays
	stack = stack[:0]
	for i := 0; i <= n; i++ {
		for len(stack) > 0 && (i == n || nums[stack[len(stack)-1]] <= nums[i]) {
			mid := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			left := -1
			if len(stack) > 0 {
				left = stack[len(stack)-1]
			}
			ans += int64(nums[mid]) * int64(mid-left) * int64(i-mid)
		}
		stack = append(stack, i)
	}

	return ans
}
