class Solution:
    def matchReplacement(self, s: str, sub: str, mappings: list[list[str]]) -> bool:
        can_replace = [[False] * 128 for _ in range(128)]
        for old, new in mappings:
            can_replace[ord(old)][ord(new)] = True

        n, m = len(s), len(sub)
        for i in range(n - m + 1):
            match = True
            for j in range(m):
                c_sub, c_s = sub[j], s[i + j]
                if c_sub != c_s and not can_replace[ord(c_sub)][ord(c_s)]:
                    match = False
                    break
            if match:
                return True

        return False
