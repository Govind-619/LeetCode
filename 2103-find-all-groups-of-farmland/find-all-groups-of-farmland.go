func findFarmland(land [][]int) [][]int {
    rows, cols := len(land), len(land[0])
    ans := [][]int{}
    for r := 0; r < rows; r++ {
        for c := 0; c < cols; c++ {
            if land[r][c] == 1 {  // the top left corner of a new field
                r2, c2 := r, c
                for ; r2 < rows && land[r2][c] == 1; r2++ {
                    for c2 = c; c2 < cols && land[r2][c2] == 1; c2++ {
                        land[r2][c2] = 0
                    }
                }
                ans = append(ans, []int{r, c, r2 - 1, c2 - 1})
            }
        }
    }
    return ans
}