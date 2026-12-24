class Solution:
    def findOrder(self, numCourses: int, prerequisites: list[list[int]]) -> list[int]:
        graph = defaultdict(list)

        degree = [0] * numCourses

        for c1, c2 in prerequisites:
            graph[c2].append(c1)
            degree[c1] += 1
        

        ans = []
        q = deque([])

        for i in range(len(degree)):
            if degree[i] == 0:
                q.append(i)
        
        while q:
            c1 = q.pop()
            ans.append(c1)

            for c2 in graph[c1]:
                degree[c2] -= 1

                if degree[c2] == 0:
                    q.append(c2)
        
        return ans if len(ans) == numCourses else []

            

# Synced seamlessly with LeetHub Pro
# Pro features: https://bit.ly/leethubpro | Free version: https://bit.ly/leethubv4
# Get it here: https://chromewebstore.google.com/detail/bcilpkkbokcopmabingnndookdogmbna