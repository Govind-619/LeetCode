import "math/bits"

func minimumCost(nums []int, cost []int, k int) int64 {
	n := len(nums)
	prefN := make([]int64, n+1)
	prefC := make([]int64, n+1)
	for i := 0; i < n; i++ {
		prefN[i+1] = prefN[i] + int64(nums[i])
		prefC[i+1] = prefC[i] + int64(cost[i])
	}

	totalC := prefC[n]
	type line struct{ m, b int64 }
	dq := make([]line, 1, n+1)
	dq[0] = line{0, 0}

	isRedundant := func(l1, l2, l3 line) bool {
		hi1, lo1 := bits.Mul64(uint64(l2.b-l1.b), uint64(l2.m-l3.m))
		hi2, lo2 := bits.Mul64(uint64(l3.b-l2.b), uint64(l1.m-l2.m))
		return hi1 > hi2 || (hi1 == hi2 && lo1 >= lo2)
	}

	var dp int64
	for r := 1; r <= n; r++ {
		x := prefN[r] + int64(k)
		for len(dq) >= 2 && dq[0].m*x+dq[0].b >= dq[1].m*x+dq[1].b {
			dq = dq[1:]
		}
		dp = prefN[r]*prefC[r] + int64(k)*totalC + dq[0].m*x + dq[0].b

		cand := line{-prefC[r], dp}
		for len(dq) >= 2 && isRedundant(dq[len(dq)-2], dq[len(dq)-1], cand) {
			dq = dq[:len(dq)-1]
		}
		dq = append(dq, cand)
	}
	return dp
}