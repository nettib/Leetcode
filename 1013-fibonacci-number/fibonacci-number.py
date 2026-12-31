class Solution:
    def fib(self, n: int) -> int:
        track = {}
        def f(n):
            if n == 0:
                return 0
            if n == 1:
                return 1
            
            if n in track:
                return track[n]
            
            track[n] = f(n - 1) + f(n - 2)
            
            return track[n]
        
        return f(n)