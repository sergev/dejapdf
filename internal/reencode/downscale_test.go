// Copyright (c) 2026 Serge Vakulenko
// SPDX-License-Identifier: MIT

package reencode

import (
	"math"
	"testing"

	"github.com/sergev/dejapdf/internal/raster"
)

// letters is a page of rings h pixels high.
func letters(w, h int) *raster.Pixmap {
	p := &raster.Pixmap{W: w, H: w, N: 1, Pix: make([]byte, w*w)}
	for i := range p.Pix {
		p.Pix[i] = 240
	}
	for y := range w {
		for x := range w {
			X, Y := x%(2*h), y%(2*h)
			in := X >= h/5 && X < h-h/5 && Y >= h/5 && Y < h-h/5
			if X < h && Y < h && !in && x/(2*h) < w/(2*h) && y/(2*h) < w/(2*h) {
				p.Pix[y*w+x] = 20
			}
		}
	}
	return p
}

// TestDownscale: a scan of much resolution is reduced to goodDPI; one of
// small print less, or not at all; one of usual resolution is kept.
func TestDownscale(t *testing.T) {
	for _, c := range []struct {
		name        string
		letter      int
		dpi, newDPI float64
	}{
		{"usual", 40, 300, 300},
		{"large", 60, 600, 300},
		{"small print", 32, 600, 450},
		{"tiny print", 24, 600, 600},
	} {
		p := letters(1200, c.letter)
		q, dpi := downscale(p, c.dpi)
		if math.Abs(dpi-c.newDPI) > 0.05*c.newDPI {
			t.Errorf("%s: %.0f dpi, want %.0f", c.name, dpi, c.newDPI)
		}
		if w := int(math.Round(float64(p.W) * dpi / c.dpi)); q.W != w || q.H != w {
			t.Errorf("%s: %dx%d at %.0f dpi from %dx%d at %.0f", c.name, q.W, q.H, dpi, p.W, p.H, c.dpi)
		}
	}
	if q, dpi := downscale(letters(600, 1000), 600); dpi != goodDPI || q.W != 300 {
		t.Errorf("no letters: %d pixels at %.0f dpi", q.W, dpi)
	}
}
