func queryResults(limit int, queries [][]int) []int {
    track := make(map[int]int)
    colors := make(map[int]int)

    var results []int

    for _, query := range queries {
        ball := query[0]
        color := query[1]

        old_color, _ := track[ball]
        _, exist := colors[old_color]
        if exist {
            colors[old_color] -= 1
        }
        if colors[old_color] == 0 {
            delete(colors, old_color)
        }

        track[ball] = color
        colors[color] += 1

        results = append(results, len(colors))

    }

    return results
}

/*
Synced seamlessly with LeetHub Pro
Pro features: https://bit.ly/leethubpro | Free version: https://bit.ly/leethubv4
Get it here: https://chromewebstore.google.com/detail/bcilpkkbokcopmabingnndookdogmbna
*/