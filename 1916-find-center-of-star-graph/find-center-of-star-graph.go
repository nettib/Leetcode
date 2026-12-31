func findCenter(edges [][]int) int {
    track := make(map[int]int)

    for _, nodes := range edges {
        n1 := nodes[0]
        n2 := nodes[1]

        track[n1] += 1
        track[n2] += 1
    }

    maxEdgeCount := 0
    maxNode := 0

    for node, edgeCount := range track {
        if edgeCount > maxEdgeCount {
            maxEdgeCount = edgeCount
            maxNode = node
        }
    }

    return maxNode
    
}
