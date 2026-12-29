class Solution:
    def queryResults(self, limit: int, queries: List[List[int]]) -> List[int]:
        track = {}
        colors = {}

        result = []

        for ball, color in queries:
            if ball not in track:
                track[ball] = 0
            if track[ball] in colors:
                colors[track[ball]] -= 1
            if track[ball] in colors and colors[track[ball]] == 0:
                del colors[track[ball]]


            track[ball] = color
            if color not in colors:
                colors[color] = 0
            colors[color] += 1
        
            result.append(len(colors))

        return result


# Synced seamlessly with LeetHub Pro
# Pro features: https://bit.ly/leethubpro | Free version: https://bit.ly/leethubv4
# Get it here: https://chromewebstore.google.com/detail/bcilpkkbokcopmabingnndookdogmbna