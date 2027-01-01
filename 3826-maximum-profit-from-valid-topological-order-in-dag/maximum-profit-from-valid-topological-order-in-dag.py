class Solution:
    def maxProfit(self, n: int, edges: List[List[int]], score: List[int]) -> int:
        pre = [0] * n
        for u, v in edges:
            pre[v] |= 1 << u

        total = 1 << n
        dp = [-1] * total
        dp[0] = 0

        for mask in range(total):
            cur = dp[mask]
            if cur == -1:
                continue
            pos = mask.bit_count() + 1
            for v in range(n):
                bit = 1 << v
                if not (mask & bit) and (mask & pre[v]) == pre[v]:
                    nxt = mask | bit
                    val = cur + pos * score[v]
                    if val > dp[nxt]:
                        dp[nxt] = val

        return dp[total - 1]