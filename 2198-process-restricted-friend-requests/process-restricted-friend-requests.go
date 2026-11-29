func friendRequests(n int, restrictions [][]int, requests [][]int) []bool {
    parent := make([]int, n)
    for i := range parent {
        parent[i] = i
    }
    find := func(i int) int {
        for parent[i] != i {
            parent[i] = parent[parent[i]]
            i = parent[i]
        }
        return i
    }

    words := (n + 63) / 64  // a mask is a row of 64-bit words
    friends, banned := make([][]uint64, n), make([][]uint64, n)
    for i := range n {
        friends[i] = make([]uint64, words)  // friends[b]: the group of leader b, bit i is person i
        friends[i][i/64] |= 1 << (i % 64)
        banned[i] = make([]uint64, words)  // banned[b]: everyone that group cannot take in
    }
    for _, restriction := range restrictions {
        x, y := restriction[0], restriction[1]
        banned[x][y/64] |= 1 << (y % 64)
        banned[y][x/64] |= 1 << (x % 64)
    }

    result := make([]bool, len(requests))
    for j, request := range requests {
        u, v := find(request[0]), find(request[1])
        ok := true  // nobody in one group is banned for the other
        for w := range words {
            ok = ok && friends[u][w]&banned[v][w] == 0
        }
        if ok {
            parent[v] = u  // the two groups join
            for w := range words {
                friends[u][w] |= friends[v][w]
                banned[u][w] |= banned[v][w]
            }
        }
        result[j] = ok
    }
    return result
}