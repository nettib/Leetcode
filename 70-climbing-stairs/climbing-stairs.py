class Solution:
    def climbStairs(self, n: int) -> int:
        track = {}

        def climb(c):
            if c == n:
                return 1
            if c >= n + 1:
                return 0
            
            if c not in track:
                track[c] = climb(c + 1) + climb(c + 2)
            
            return track[c]
        
        return climb(0)

