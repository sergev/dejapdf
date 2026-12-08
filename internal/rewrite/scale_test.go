// Copyright (c) 2026 Serge Vakulenko
// SPDX-License-Identifier: MIT

package rewrite

import (
	"bytes"
	"fmt"
	"os"
	"testing"

	"github.com/sergev/dejapdf/internal/pdf"
	"github.com/sergev/dejapdf/internal/pdfread"
)

// TestScale scales one page of links.pdf, alone and in a selection, and
// checks its box, content and link, and that the others are the same.
func TestScale(t *testing.T) {
	data, err := os.ReadFile("../../testdata/pdf/links.pdf")
	if err != nil {
		t.Fatal(err)
	}
	r, err := pdfread.Open(data)
	if err != nil {
		t.Fatal(err)
	}
	p1, _ := r.Pages()
	const s = 0.25
	rects := func(r *pdfread.Reader, p pdfread.Page, s float64) (out []string) {
		as, _ := r.Resolve(p.Dict["Annots"]).(pdf.Array)
		for _, a := range as {
			box, _ := r.Resolve(r.Resolve(a).(pdf.Dict)["Rect"]).(pdf.Array)
			for _, v := range box {
				f, ok := v.(float64)
				if i, isInt := v.(int); isInt {
					f, ok = float64(i), true
				}
				if !ok {
					t.Fatalf("/Rect %v", box)
				}
				out = append(out, fmt.Sprintf("%.2f", f*s))
			}
		}
		return out
	}
	n := 0
	for i := range p1 { // the first page with links
		if len(rects(r, p1[i], 1)) > 0 {
			n = i
			break
		}
	}
	for _, sel := range [][]int{nil, {1, n}} {
		var out bytes.Buffer
		if err := Select(r, &out, nil, sel, map[int]Size{n: {Scale: s}}, nil); err != nil {
			t.Fatal(err)
		}
		r2, err := pdfread.Open(out.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		p2, _ := r2.Pages()
		order := sel
		if sel == nil {
			order = []int{0, 1, 2, 3}
		}
		if len(p2) != len(order) {
			t.Fatalf("%d pages, want %d", len(p2), len(order))
		}
		for k, i := range order {
			a, b, f, cm := p1[i], p2[k], 1.0, ""
			if i == n {
				f, cm = s, "0.25 0 0 0.25 0 0 cm\n"
			}
			for j := range a.MediaBox {
				if b.MediaBox[j] != a.MediaBox[j]*f {
					t.Errorf("page %d: box %v, from %v", i+1, b.MediaBox, a.MediaBox)
					break
				}
			}
			if got, want := contents(r2, b.Dict), cm+string(contents(r, a.Dict)); string(got) != want {
				t.Errorf("page %d: content differs", i+1)
			}
			if got, want := rects(r2, b, 1), rects(r, a, f); fmt.Sprint(got) != fmt.Sprint(want) {
				t.Errorf("page %d: links at %v, want %v", i+1, got, want)
			}
		}
	}
}

func TestScaleDest(t *testing.T) {
	data, err := os.ReadFile("../../testdata/pdf/links.pdf")
	if err != nil {
		t.Fatal(err)
	}
	r, err := pdfread.Open(data)
	if err != nil {
		t.Fatal(err)
	}
	c := &copier{r: r, scaled: map[int]float64{7: 0.5}}
	page, other := pdf.Ref(7), pdf.Ref(8)
	for _, x := range []struct{ in, want pdf.Array }{
		{pdf.Array{page, pdf.Name("XYZ"), 10, 20.5, 2}, pdf.Array{page, pdf.Name("XYZ"), 5.0, 10.25, 2}},
		{pdf.Array{page, pdf.Name("XYZ"), nil, 20, nil}, pdf.Array{page, pdf.Name("XYZ"), nil, 10.0, nil}},
		{pdf.Array{page, pdf.Name("FitR"), 2, 4, 6, 8}, pdf.Array{page, pdf.Name("FitR"), 1.0, 2.0, 3.0, 4.0}},
		{pdf.Array{page, pdf.Name("Fit")}, pdf.Array{page, pdf.Name("Fit")}},
		{pdf.Array{other, pdf.Name("XYZ"), 10, 20, 0}, pdf.Array{other, pdf.Name("XYZ"), 10, 20, 0}},
		{pdf.Array{page, 10, 20}, pdf.Array{page, 10, 20}},
	} {
		if got := c.scaleDest(x.in); fmt.Sprint(got) != fmt.Sprint(x.want) {
			t.Errorf("%v: %v, want %v", x.in, got, x.want)
		}
	}
}
