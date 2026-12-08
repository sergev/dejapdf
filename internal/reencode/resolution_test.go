// Copyright (c) 2026 Serge Vakulenko
// SPDX-License-Identifier: MIT

package reencode

import (
	"testing"

	"github.com/sergev/dejapdf/internal/scan"
)

func TestResolution(t *testing.T) {
	for _, c := range []struct {
		w, h      int
		dpi, want float64
	}{
		{2100, 2800, 72, 200},   // a pixel to a point
		{3012, 8000, 72, 400},   // no more than maxDPI
		{9900, 14000, 300, 300}, // a large sheet
		{850, 1100, 100, 100},   // a low resolution scan
	} {
		u := scan.Use{Image: &scan.Image{Width: c.w, Height: c.h}, DPIX: c.dpi, DPIY: c.dpi}
		if got := resolution(u); got != c.want {
			t.Errorf("%dx%d at %v dpi: %v, want %v", c.w, c.h, c.dpi, got, c.want)
		}
	}
}
