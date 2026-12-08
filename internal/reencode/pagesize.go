// Copyright (c) 2026 Serge Vakulenko
// SPDX-License-Identifier: MIT

package reencode

import (
	"slices"

	"github.com/sergev/dejapdf/internal/pdf"
	"github.com/sergev/dejapdf/internal/pdfread"
	"github.com/sergev/dejapdf/internal/rewrite"
	"github.com/sergev/dejapdf/internal/scan"
)

// oversize is how many times longer than the usual page of the document
// a page is to be scaled down. A fold-out is 2 to 2.5 times.
const oversize = 2.5

// A scan covering up to withMargins of its page has margins around it;
// one from fullPage up is the page.
const (
	withMargins = 0.9
	fullPage    = 0.95
)

// pageSizes returns how to resize the scanned pages, by index, that are
// unlike the others, to the usual length: the median of those that are
// up to maxPage long and not cropped.
//
//   - Pages with margins around the scan, where most are the scan alone,
//     are cropped to it and scaled.
//   - Pages far larger than usual, their scan under minDPI (a pixel to
//     a point), are scaled. There is none if all are large.
func pageSizes(r *pdfread.Reader, doc *scan.Document) map[int]rewrite.Size {
	pages, err := r.Pages()
	if err != nil || len(pages) != len(doc.Pages) {
		return nil
	}
	scanned, full := 0, 0
	for i := range doc.Pages {
		if p := &doc.Pages[i]; p.Scanned {
			scanned++
			if coverage(p) >= fullPage {
				full++
			}
		}
	}
	sizes := map[int]rewrite.Size{}
	long := make([]float64, len(pages))
	var usual []float64
	for i, pg := range pages {
		p := &doc.Pages[i]
		b := pg.CropBox
		if 2*full > scanned {
			if crop, ok := margins(r, pg, p); ok {
				sizes[i] = rewrite.Size{Crop: crop}
				b = crop
			}
		}
		long[i] = max(b[2]-b[0], b[3]-b[1])
		if _, cropped := sizes[i]; !cropped && p.Scanned && long[i] > 0 && long[i] <= 72*maxPage {
			usual = append(usual, long[i])
		}
	}
	if len(usual) == 0 {
		return nil
	}
	slices.Sort(usual)
	want := usual[len(usual)/2]
	for i := range pages {
		p := &doc.Pages[i]
		if s, ok := sizes[i]; ok {
			s.Scale = want / long[i]
			sizes[i] = s
			continue
		}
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
			sizes[i] = rewrite.Size{Scale: want / long[i]}
		}
	}
	return sizes
}

// coverage is the part of p its scan images cover.
func coverage(p *scan.Page) float64 {
	c := 0.0
	for _, u := range p.Uses {
		if p.IsScan(u) {
			c += u.Coverage
		}
	}
	return c
}

// margins returns the box of the scan of a page with margins around it,
// and nothing in them: one image is all the page shows.
func margins(r *pdfread.Reader, pg pdfread.Page, p *scan.Page) ([4]float64, bool) {
	var b [4]float64
	if !p.Scanned || len(p.Uses) != 1 || p.Text > 0 || p.Drawn > 0 || p.Uses[0].Coverage > withMargins {
		return b, false
	}
	if as, ok := r.Resolve(pg.Dict["Annots"]).(pdf.Array); ok && len(as) > 0 {
		return b, false
	}
	b, c := p.Uses[0].Bounds(), pg.CropBox
	b = [4]float64{max(b[0], c[0]), max(b[1], c[1]), min(b[2], c[2]), min(b[3], c[3])}
	return b, b[2] > b[0] && b[3] > b[1]
}
