func findOrder(numCourses int, prerequisites [][]int) []int {
    graph := make(map[int][]int)
    degree := make([]int, numCourses)

    for _, courses := range prerequisites {
        graph[courses[1]] = append(graph[courses[1]], courses[0])
        degree[courses[0]] += 1
    }

    ans := []int{}
    q := []int{}

    for i, course := range degree {
        if course == 0 {
            q = append(q, i)
        }
    }

    for len(q) > 0 {
        c1 := q[0]
        q = q[1:]
        ans= append(ans, c1)

        for _, c2 := range graph[c1] {
            degree[c2] -= 1

            if degree[c2] == 0 {
                q = append(q, c2)
            }
        }
    }

    if len(ans) == numCourses {
        return ans
    }

    return []int{}
}

/*
Synced seamlessly with LeetHub Pro
Pro features: https://bit.ly/leethubpro | Free version: https://bit.ly/leethubv4
Get it here: https://chromewebstore.google.com/detail/bcilpkkbokcopmabingnndookdogmbna
*/