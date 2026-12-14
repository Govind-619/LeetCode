func countPyramids(grid [][]int) int {
    n := len(grid[0])
    count := func(G [][]int) int {
        ans, prv, cur := 0, make([]int, n), make([]int, n)
        for _, row := range G {
            cur[0], cur[n-1] = row[0], row[n-1]
            for c := 1; c < n-1; c++ {
                above := min(prv[c-1], prv[c], prv[c+1])
                cur[c] = row[c] * (above + 1)
                ans += row[c] * above
            }
            prv, cur = cur, prv
        }
        return ans
    }

    flipped := slices.Clone(grid)
    slices.Reverse(flipped)
    return count(grid) + count(flipped)
}