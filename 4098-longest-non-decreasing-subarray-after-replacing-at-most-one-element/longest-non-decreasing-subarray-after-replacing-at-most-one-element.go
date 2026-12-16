package main

func longestSubarray(nums []int) int {
	n := len(nums)
	if n <= 2 {
		return n
	}

	left := make([]int, n)
	right := make([]int, n)
	for i := 0; i < n; i++ {
		left[i] = 1
		right[i] = 1
	}

	for i := 1; i < n; i++ {
		if nums[i-1] <= nums[i] {
			left[i] = left[i-1] + 1
		}
	}

	for i := n - 2; i >= 0; i-- {
		if nums[i] <= nums[i+1] {
			right[i] = right[i+1] + 1
		}
	}

	ans := 1
	for i := 0; i < n; i++ {
		if left[i] > ans {
			ans = left[i]
		}
		if i > 0 && left[i-1]+1 > ans {
			ans = left[i-1] + 1
		}
		if i+1 < n && right[i+1]+1 > ans {
			ans = right[i+1] + 1
		}
		if i > 0 && i+1 < n && nums[i-1] <= nums[i+1] {
			if left[i-1]+right[i+1]+1 > ans {
				ans = left[i-1] + right[i+1] + 1
			}
		}
	}

	return ans
}
