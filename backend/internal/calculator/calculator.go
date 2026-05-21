package calculator

import (
	"math"
	"sort"
)

type Result struct {
	Packs      map[int]int `json:"packs"`
	TotalItems int         `json:"total_items"`
	TotalPacks int         `json:"total_packs"`
}

// Calculate returns the optimal pack breakdown for the given order and pack sizes.
func Calculate(order int, packSizes []int) Result {
	if order <= 0 || len(packSizes) == 0 {
		return Result{Packs: map[int]int{}}
	}

	// Sort descending so reconstruction prefers larger packs first.
	sizes := make([]int, len(packSizes))
	copy(sizes, packSizes)
	sort.Sort(sort.Reverse(sort.IntSlice(sizes)))

	maxPack := sizes[0]

	// Worst-case overshoot is one extra large pack.
	limit := order + maxPack

	const inf = math.MaxInt32

	// dp[i] = minimum number of packs to ship exactly i items.
	dp := make([]int, limit+1)
	// from[i] = which pack size was added last to reach i items (for reconstruction).
	from := make([]int, limit+1)

	for i := 1; i <= limit; i++ {
		dp[i] = inf
	}

	for i := 1; i <= limit; i++ {
		for _, pack := range sizes {
			if i < pack || dp[i-pack] == inf {
				continue
			}
			if dp[i-pack]+1 < dp[i] {
				dp[i] = dp[i-pack] + 1
				from[i] = pack
			}
		}
	}

	// Rule 2: find the smallest reachable amount that covers the order.
	bestAmount := 0
	for i := order; i <= limit; i++ {
		if dp[i] != inf {
			bestAmount = i
			break
		}
	}

	// Reconstruct which packs were chosen by following the from[] trail.
	packs := make(map[int]int)
	for curr := bestAmount; curr > 0; {
		p := from[curr]
		packs[p]++
		curr -= p
	}

	return Result{
		Packs:      packs,
		TotalItems: bestAmount,
		TotalPacks: dp[bestAmount],
	}
}
