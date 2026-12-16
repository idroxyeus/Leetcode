from typing import List


class Solution:
    def longestSubarray(self, nums: List[int]) -> int:
        n = len(nums)
        if n <= 2:
            return n

        # left[i]: length of longest non-decreasing subarray ending at i
        left = [1] * n
        for i in range(1, n):
            if nums[i - 1] <= nums[i]:
                left[i] = left[i - 1] + 1

        # right[i]: length of longest non-decreasing subarray starting at i
        right = [1] * n
        for i in range(n - 2, -1, -1):
            if nums[i] <= nums[i + 1]:
                right[i] = right[i + 1] + 1

        ans = max(left)

        for i in range(n):
            # Extend a streak by 1 by replacing a neighbor
            if i > 0:
                ans = max(ans, left[i - 1] + 1)
            if i + 1 < n:
                ans = max(ans, right[i + 1] + 1)

            # Replace nums[i] to bridge left[i - 1] and right[i + 1]
            if i > 0 and i + 1 < n and nums[i - 1] <= nums[i + 1]:
                ans = max(ans, left[i - 1] + right[i + 1] + 1)

        return ans
