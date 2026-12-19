class Solution:
    def isPrefixString(self, s: str, words: list[str]) -> bool:
        idx = 0
        n = len(s)
        
        for word in words:
            if not s.startswith(word, idx):
                return False
            idx += len(word)
            if idx == n:
                return True
                
        return False