class Solution:
    def minimumBuckets(self, hamsters: str) -> int:
        n = len(hamsters)
        buckets = 0
        i = 0

        while i < n:
            if hamsters[i] == "H":
                # Prefer placing a bucket on the right so it can also feed i + 2
                if i + 1 < n and hamsters[i + 1] == ".":
                    buckets += 1
                    i += 2  # Current hamster is fed; skip the bucket slot
                elif i > 0 and hamsters[i - 1] == ".":
                    buckets += 1
                else:
                    return -1
            i += 1

        return buckets
