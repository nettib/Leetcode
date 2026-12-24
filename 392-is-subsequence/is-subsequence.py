class Solution:
    def isSubsequence(self, s: str, t: str) -> bool:
        s_idx = 0
        
        for i in range(len(t)):
            if s_idx == len(s):
                return True
            if t[i] == s[s_idx]:
                s_idx += 1
        
        return s_idx == len(s)


# Synced seamlessly with LeetHub Pro
# Pro features: https://bit.ly/leethubpro | Free version: https://bit.ly/leethubv4
# Get it here: https://chromewebstore.google.com/detail/bcilpkkbokcopmabingnndookdogmbna