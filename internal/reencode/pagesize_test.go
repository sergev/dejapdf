// Copyright (c) 2026 Serge Vakulenko
// SPDX-License-Identifier: MIT

package reencode

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/sergev/dejapdf/internal/rewrite"
)

// TestPageSizes enlarges pages of a scanned book: those far larger than
// the rest are scaled back; a fold-out, or a book all large, is not.
func TestPageSizes(t *testing.T) {
	data, err := os.ReadFile("../../testdata/pdf/digits.pdf")
	if err != nil {
		t.Fatal(err)
	}
	r, doc := open(t, data)
	all := map[int]float64{}
	for i := range doc.Pages {
		all[i] = 5
	}
	for _, c := range []struct {
		name    string
		enlarge map[int]float64
		want    map[int]float64
	}{
		{"as it is", nil, nil},
		{"two large", map[int]float64{1: 5, 4: 8}, map[int]float64{1: 1. / 5, 4: 1. / 8}},
		{"fold-out", map[int]float64{2: 2}, nil},
		{"all large", all, nil},
	} {
		var big bytes.Buffer
		sizes := map[int]rewrite.Size{}
		for i, s := range c.enlarge {
			sizes[i] = rewrite.Size{Scale: s}
		}
		if err := rewrite.Select(r, &big, nil, nil, sizes, nil); err != nil {
			t.Fatal(err)
		}
		r2, doc2 := open(t, big.Bytes())
		got := pageSizes(r2, doc2)
		if len(got) != len(c.want) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
			continue
		}
		for i, s := range c.want {
			if math.Abs(got[i].Scale-s) > 1e-6 || got[i].Crop != [4]float64{} {
				t.Errorf("%s: page %d: %v, want %v", c.name, i+1, got[i], s)
			}
		}
	}
}

// TestMargins: a page with margins around the scan is cropped where most
// pages have none, unless something else is drawn or there are links.
func TestMargins(t *testing.T) {
	const (
		full   = "600 0 0 1000 0 0 cm /I Do"
		narrow = "q 400 0 0 800 100 20 cm /I Do Q"
	)
	crop := rewrite.Size{Scale: 1000.0 / 800, Crop: [4]float64{100, 20, 500, 820}}
	for _, c := range []struct {
		name, content, annots string
		others                string // what the other pages draw
		want                  map[int]rewrite.Size
	}{
		{"margins", narrow, "", full, map[int]rewrite.Size{0: crop}},
		{"white fill", narrow + " 1 1 1 rg 0 0 50 840 re f", "", full, map[int]rewrite.Size{0: crop}},
		{"hidden text", narrow + " BT 3 Tr (a) Tj ET", "", full, map[int]rewrite.Size{0: crop}},
		{"black fill", narrow + " 0 0 50 840 re f", "", full, nil},
		{"white fill undone", narrow + " q 1 g Q 0 0 50 840 re f", "", full, nil},
		{"line", narrow + " 1 g 0 0 m 50 840 l S", "", full, nil},
		{"link", narrow, "/Annots[<</Subtype/Link/Rect[0 0 9 9]>>]", full, nil},
		{"all with margins", narrow, "", "400 0 0 800 100 100 cm /I Do", nil},
	} {
		// No xref table: the reader finds the objects.
		var b strings.Builder
		b.WriteString("%PDF-1.4\n1 0 obj <</Type/Catalog/Pages 2 0 R>> endobj\n" +
			"2 0 obj <</Type/Pages/Kids[10 0 R 12 0 R 14 0 R 16 0 R]/Count 4/Resources<</XObject<</I 5 0 R>>>>>> endobj\n" +
			"5 0 obj <</Subtype/Image/Width 2000/Height 3000/BitsPerComponent 8/ColorSpace/DeviceGray/Length 1>> stream\n" +
			"x\nendstream endobj\n")
		for i := range 4 {
			content, box, annots := c.others, "0 0 600 1000", ""
			if i == 0 {
				content, box, annots = c.content, "0 0 600 840", c.annots
			}
			fmt.Fprintf(&b, "%d 0 obj <</Type/Page/Parent 2 0 R/MediaBox[%s]/Contents %d 0 R%s>> endobj\n", 10+2*i, box, 11+2*i, annots)
			fmt.Fprintf(&b, "%d 0 obj <</Length %d>> stream\n%s\nendstream endobj\n", 11+2*i, len(content), content)
		}
		b.WriteString("trailer <</Root 1 0 R>>\n")
		r, doc := open(t, []byte(b.String()))
		if got := pageSizes(r, doc); len(got) != len(c.want) || got[0] != c.want[0] {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
			continue
		}
		var out bytes.Buffer
		if err := rewrite.Select(r, &out, nil, nil, c.want, nil); err != nil {
			t.Fatal(err)
		}
		r2, _ := open(t, out.Bytes())
		pages, err := r2.Pages()
		if err != nil {
			t.Fatal(err)
		}
		want := [4]float64{0, 0, 600, 840}
		if len(c.want) > 0 {
			want = [4]float64{125, 25, 625, 1025}
		}
		if pages[0].MediaBox != want || pages[0].CropBox != want {
			t.Errorf("%s: box %v, want %v", c.name, pages[0].MediaBox, want)
		}
	}
}
