// Copyright (c) 2026 Serge Vakulenko
// SPDX-License-Identifier: MIT

package reencode

import (
	"slices"

	"github.com/sergev/dejapdf/internal/pdfread"
	"github.com/sergev/dejapdf/internal/scan"
)

// oversize is how many times longer than the usual page of the document
// a page is to be scaled down. A fold-out is 2 to 2.5 times.
const oversize = 2.5

// pageScales returns the scale, by page index, of the scanned pages made
// far larger than the others, their scan under minDPI (a pixel to a
// point): to the median length of those up to maxPage. There is none
// in a document of large pages only.
func pageScales(r *pdfread.Reader, doc *scan.Document) map[int]float64 {
	pages, err := r.Pages()
	if err != nil || len(pages) != len(doc.Pages) {
		return nil
	}
	long := make([]float64, len(pages))
	var usual []float64
	for i, p := range pages {
		b := p.CropBox
		long[i] = max(b[2]-b[0], b[3]-b[1])
		if doc.Pages[i].Scanned && long[i] > 0 && long[i] <= 72*maxPage {
			usual = append(usual, long[i])
		}
	}
	if len(usual) == 0 {
		return nil
	}
	slices.Sort(usual)
	want := usual[len(usual)/2]
	scale := map[int]float64{}
	for i := range pages {
		p := &doc.Pages[i]
		if !p.Scanned || long[i] <= max(72*maxPage, oversize*want) {
			continue
		}
		dpi := 0.0
		for _, u := range p.Uses {
			if p.IsScan(u) {
				dpi = max(dpi, u.DPIX, u.DPIY)
			}
		}
		if dpi < minDPI {
			scale[i] = want / long[i]
		}
	}
	return scale
}
