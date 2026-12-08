// Copyright (c) 2026 Serge Vakulenko
// SPDX-License-Identifier: MIT

package rewrite

import (
	"math"
	"strconv"

	"github.com/sergev/dejapdf/internal/pdf"
	"github.com/sergev/dejapdf/internal/pdfread"
)

// Size is how to resize a page: cropped to Crop, in its own units,
// unless that is empty, then scaled by Scale.
type Size struct {
	Scale float64
	Crop  [4]float64
}

// resizePages arranges for pages, by index, to be written resized: their
// boxes, content and annotations, and the destinations in them.
func (c *copier) resizePages(sizes map[int]Size) error {
	if len(sizes) == 0 {
		return nil
	}
	pages, err := c.r.Pages()
	if err != nil {
		return err
	}
	c.scaled = map[int]float64{}
	for i, p := range pages {
		size, n := sizes[i], int(p.Ref)
		s := size.Scale
		if s <= 0 || n == 0 || c.drop[n] || c.scaled[n] != 0 || !c.scalable(p) {
			continue
		}
		c.scaled[n] = s
		d, ok := c.changed[n]
		if !ok {
			d = cloneDict(p.Dict)
		}
		if b := size.Crop; b[2] > b[0] && b[3] > b[1] {
			p.MediaBox, p.CropBox = b, b
			for _, k := range []string{"BleedBox", "TrimBox", "ArtBox"} {
				delete(d, k)
			}
		}
		d["MediaBox"] = scaleBox(p.MediaBox, s)
		delete(d, "CropBox")
		if p.CropBox != p.MediaBox {
			d["CropBox"] = scaleBox(p.CropBox, s)
		}
		for _, k := range []string{"BleedBox", "TrimBox", "ArtBox"} {
			if v, ok := d[k]; ok {
				d[k] = c.scaleNumbers(v, s, 0)
			}
		}
		f := strconv.FormatFloat(s, 'f', -1, 64)
		content := pdf.Array{&Stream{Dict: pdf.Dict{}, Data: []byte(f + " 0 0 " + f + " 0 0 cm\n")}}
		switch v := c.r.Resolve(d["Contents"]).(type) {
		case pdf.Array:
			content = append(content, v...)
		case *pdfread.Stream:
			content = append(content, d["Contents"])
		}
		d["Contents"] = content
		if as, ok := c.r.Resolve(d["Annots"]).(pdf.Array); ok {
			out := make(pdf.Array, len(as))
			for j, v := range as {
				out[j] = c.scaleAnnot(v, s)
			}
			d["Annots"] = out
		}
		c.changed[n] = d
	}
	return nil
}

// scalable reports whether p has nothing measured in page units that
// resizePages leaves alone: patterns (not under the CTM), form fields,
// article beads, viewports.
func (c *copier) scalable(p pdfread.Page) bool {
	for _, k := range []string{"UserUnit", "B", "VP"} {
		if c.r.Resolve(p.Dict[k]) != nil {
			return false
		}
	}
	if pat, ok := c.r.Resolve(p.Resources["Pattern"]).(pdf.Dict); ok && len(pat) > 0 {
		return false
	}
	as, _ := c.r.Resolve(p.Dict["Annots"]).(pdf.Array)
	for _, v := range as {
		if a, ok := c.r.Resolve(v).(pdf.Dict); ok && c.r.Resolve(a["Subtype"]) == pdf.Name("Widget") {
			return false
		}
	}
	return true
}

// scaleAnnot scales where an annotation is; its appearance follows the
// /Rect. An indirect one is changed when written.
func (c *copier) scaleAnnot(v any, s float64) any {
	a, ok := c.r.Resolve(v).(pdf.Dict)
	if !ok {
		return v
	}
	ref, _ := v.(pdf.Ref)
	if _, done := c.changed[int(ref)]; done && ref != 0 {
		return v
	}
	a = cloneDict(a)
	for _, k := range []string{"Rect", "QuadPoints", "L", "Vertices", "InkList", "CL", "RD"} {
		if x, ok := a[k]; ok {
			a[k] = c.scaleNumbers(x, s, 0)
		}
	}
	if ref == 0 {
		return a
	}
	c.changed[int(ref)] = a
	return ref
}

// scaleDest scales the coordinates of v if it is a destination in a
// scaled page: [page /XYZ left top zoom], [page /FitH top] and so on.
func (c *copier) scaleDest(v pdf.Array) pdf.Array {
	if len(c.scaled) == 0 || len(v) < 3 {
		return v
	}
	ref, _ := v[0].(pdf.Ref)
	s, ok := c.scaled[int(ref)]
	if !ok {
		return v
	}
	n := len(v)
	switch v[1] {
	case pdf.Name("XYZ"):
		n = min(n, 4) // not the zoom
	case pdf.Name("FitH"), pdf.Name("FitV"), pdf.Name("FitR"), pdf.Name("FitBH"), pdf.Name("FitBV"):
	default:
		return v
	}
	out := append(pdf.Array{}, v...)
	for i := 2; i < n; i++ {
		out[i] = c.scaleNumbers(v[i], s, 0)
	}
	return out
}

// scaleNumbers is v with its numbers, in arrays too, scaled.
func (c *copier) scaleNumbers(v any, s float64, depth int) any {
	switch x := c.r.Resolve(v).(type) {
	case int:
		return scaleNumber(float64(x), s)
	case float64:
		return scaleNumber(x, s)
	case pdf.Array:
		if depth > 4 {
			return v
		}
		out := make(pdf.Array, len(x))
		for i, e := range x {
			out[i] = c.scaleNumbers(e, s, depth+1)
		}
		return out
	}
	return v
}

func scaleBox(b [4]float64, s float64) pdf.Array {
	out := make(pdf.Array, 4)
	for i, v := range b {
		out[i] = scaleNumber(v, s)
	}
	return out
}

// scaleNumber is v × s to 1/1000 of a point.
func scaleNumber(v, s float64) float64 { return math.Round(v*s*1000) / 1000 }
