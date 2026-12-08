// Copyright (c) 2026 Serge Vakulenko
// SPDX-License-Identifier: MIT

package reencode

import (
	"runtime"
	"sync/atomic"
	"testing"
)

// TestParallelWithin checks that every job runs once, within the
// budget, and one larger than it alone.
func TestParallelWithin(t *testing.T) {
	const budget = 10
	cost := func(i int) int64 { return []int64{3, 4, 25, 1, 10}[i%5] }
	var used, running atomic.Int64
	ran := make([]atomic.Int32, 200)
	parallelWithin(budget, len(ran), cost, func(i int) {
		c := cost(i)
		u, r := used.Add(c), running.Add(1)
		if u > budget && r > 1 {
			t.Errorf("job %d: %d jobs use %d of %d", i, r, u, budget)
		}
		runtime.Gosched()
		ran[i].Add(1)
		running.Add(-1)
		used.Add(-c)
	})
	for i := range ran {
		if n := ran[i].Load(); n != 1 {
			t.Errorf("job %d ran %d times", i, n)
		}
	}
}
