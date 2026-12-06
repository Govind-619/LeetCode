func validArrangement(pairs [][]int) [][]int {
    adj := make(map[int][]int, len(pairs))
    balance := make(map[int]int, len(pairs))

    for _, edge := range pairs {
        u, v := edge[0], edge[1]
        adj[u] = append(adj[u], v)
        balance[u]++
        balance[v]--
    }

    start := pairs[0][0]
    for node, deg := range balance {
        if deg == 1 {
            start = node
            break
        }
    }

    result := make([][]int, len(pairs))
    writeIdx := len(pairs) - 1
    st := []int{start}

    prevNode := -1
    hasPrev := false

    for len(st) > 0 {
        curr := st[len(st)-1]
        neighbors := adj[curr]
        if len(neighbors) > 0 {
            next := neighbors[len(neighbors)-1]
            adj[curr] = neighbors[:len(neighbors)-1]
            st = append(st, next)
        } else {
            st = st[:len(st)-1]
            if hasPrev {
                result[writeIdx] = []int{curr, prevNode}
                writeIdx--
            }
            prevNode = curr
            hasPrev = true
        }
    }

    return result
}