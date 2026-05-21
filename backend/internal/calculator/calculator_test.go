package calculator_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/wilsonchaves/pack-calculator/internal/calculator"
)

var defaultPacks = []int{250, 500, 1000, 2000, 5000}

func TestCalculate(t *testing.T) {
	tests := []struct {
		name      string
		order     int
		packSizes []int
		wantItems int
		wantPacks map[int]int
	}{
		{
			name:      "order 1 -> 1x250",
			order:     1,
			packSizes: defaultPacks,
			wantItems: 250,
			wantPacks: map[int]int{250: 1},
		},
		{
			name:      "order 250 -> 1x250",
			order:     250,
			packSizes: defaultPacks,
			wantItems: 250,
			wantPacks: map[int]int{250: 1},
		},
		{
			name:      "order 251 -> 1x500 (not 2x250)",
			order:     251,
			packSizes: defaultPacks,
			wantItems: 500,
			wantPacks: map[int]int{500: 1},
		},
		{
			name:      "order 501 -> 1x500 + 1x250",
			order:     501,
			packSizes: defaultPacks,
			wantItems: 750,
			wantPacks: map[int]int{500: 1, 250: 1},
		},
		{
			name:      "order 12001 -> 2x5000 + 1x2000 + 1x250",
			order:     12001,
			packSizes: defaultPacks,
			wantItems: 12250,
			wantPacks: map[int]int{5000: 2, 2000: 1, 250: 1},
		},
		{
			name:      "edge case: packs [23,31,53] order 500000",
			order:     500000,
			packSizes: []int{23, 31, 53},
			wantItems: 500000,
			wantPacks: map[int]int{53: 9429, 31: 7, 23: 2},
		},
		{
			name:      "order 0 -> empty result",
			order:     0,
			packSizes: defaultPacks,
			wantItems: 0,
			wantPacks: map[int]int{},
		},
		{
			name:      "no solution possible — empty pack sizes",
			order:     100,
			packSizes: []int{},
			wantItems: 0,
			wantPacks: map[int]int{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := calculator.Calculate(tc.order, tc.packSizes)

			assert.Equal(t, tc.wantItems, got.TotalItems)

			for pack, qty := range tc.wantPacks {
				assert.Equal(t, qty, got.Packs[pack])
			}
		})
	}
}
