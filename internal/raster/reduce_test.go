// Copyright (c) 2026 Serge Vakulenko
// SPDX-License-Identifier: MIT

package raster

import (
	"math"
	"testing"
)

// TestReduce checks each pixel against the area it covers, summed at
// the common multiple of the sizes.
func TestReduce(t *testing.T) {
	for _, c := range []struct{ w, h, w2, h2, n int }{
		{12, 9, 12, 9, 1}, {12, 10, 6, 5, 3}, {13, 11, 9, 7, 3}, {20, 7, 3, 1, 4}, {1, 1, 1, 1, 1},
	} {
		p := &Pixmap{W: c.w, H: c.h, N: c.n, Pix: make([]byte, c.w*c.h*c.n)}
		for i := range p.Pix {
			p.Pix[i] = byte(i * 97)
		}
		got := p.Reduce(c.w2, c.h2)
		for y := range c.h2 {
			for x := range c.w2 {
				for k := range c.n {
					sum := 0
					for Y := y * c.h; Y < (y+1)*c.h; Y++ {
						for X := x * c.w; X < (x+1)*c.w; X++ {
							sum += int(p.Pix[(Y/c.h2*c.w+X/c.w2)*c.n+k])
						}
					}
					want := float64(sum) / float64(c.w*c.h)
					if v := float64(got.Pix[(y*c.w2+x)*c.n+k]); math.Abs(v-want) > 0.51 {
						t.Fatalf("%v: pixel %d,%d: %v, want %.2f", c, x, y, v, want)
					}
				}
			}
		}
	}
}
