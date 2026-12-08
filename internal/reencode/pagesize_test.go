// Copyright (c) 2026 Serge Vakulenko
// SPDX-License-Identifier: MIT

package reencode

import (
	"bytes"
	"math"
	"os"
	"testing"

	"github.com/sergev/dejapdf/internal/rewrite"
)

// TestPageScales enlarges pages of a scanned book: those far larger than
// the rest are scaled back; a fold-out, or a book all large, is not.
func TestPageScales(t *testing.T) {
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
		if err := rewrite.Select(r, &big, nil, nil, c.enlarge, nil); err != nil {
			t.Fatal(err)
		}
		r2, doc2 := open(t, big.Bytes())
		got := pageScales(r2, doc2)
		if len(got) != len(c.want) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
			continue
		}
		for i, s := range c.want {
			if math.Abs(got[i]-s) > 1e-6 {
				t.Errorf("%s: page %d: %v, want %v", c.name, i+1, got[i], s)
			}
		}
	}
}
