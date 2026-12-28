func minLights(lights []int) int {
    n := len(lights)
    lit := make([]int, n+1)
    for i, v := range lights {
        if v > 0 {
            lit[max(0, i-v)]++
            lit[min(n, i+v+1)]--
        }
    }

    for i := 1; i <= n; i++ {  // from the two ends to bulbs per cell
        lit[i] += lit[i-1]
    }
    ans := 0
    for i := 0; i < n; {
        if lit[i] > 0 {
            i++
        } else {  // dark: a new bulb at i + 1 lights i, i + 1, i + 2
            ans++
            i += 3
        }
    }
    return ans
}