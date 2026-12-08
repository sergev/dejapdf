// Copyright (c) 2026 Serge Vakulenko
// SPDX-License-Identifier: MIT

package reencode

import (
	"math"
	"slices"

	"github.com/sergev/dejapdf/internal/raster"
	"github.com/sergev/dejapdf/internal/segment"
	"github.com/sergev/dejapdf/internal/shapes"
)

// Scans over highDPI are reduced to goodDPI, but letters to no less than
// minLetter pixels: small print keeps its resolution.
const (
	highDPI   = 350
	goodDPI   = 300
	minLetter = 24
)

// downscale reduces a scan of more resolution than its text needs, and
// returns its new dpi.
func downscale(p *raster.Pixmap, dpi float64) (*raster.Pixmap, float64) {
	if dpi <= highDPI {
		return p, dpi
	}
	f := goodDPI / dpi
	if h := letterHeight(p, dpi); h > 0 {
		f = max(f, minLetter/h)
	}
	if f > goodDPI/float64(highDPI) {
		return p, dpi // little to gain
	}
	w := max(1, int(math.Round(f*float64(p.W))))
	h := max(1, int(math.Round(f*float64(p.H))))
	return p.Reduce(w, h), f * dpi
}

// letterHeight is the median height of the marks of p of the size of
// letters (1/50 to 1/3 inch), measured at half the resolution; 0 if
// they are few.
func letterHeight(p *raster.Pixmap, dpi float64) float64 {
	m := segment.Mask(p.Reduce((p.W+1)/2, (p.H+1)/2), dpi/2)
	var hs []int
	for _, c := range shapes.Components(m) {
		if h := c.Y1 - c.Y0; float64(h) >= dpi/100 && float64(h) <= dpi/6 && c.X1-c.X0 >= h/4 {
			hs = append(hs, h)
		}
	}
	if len(hs) < 50 {
		return 0
	}
	slices.Sort(hs)
	return 2 * float64(hs[len(hs)/2])
}
