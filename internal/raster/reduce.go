// Copyright (c) 2026 Serge Vakulenko
// SPDX-License-Identifier: MIT

package raster

// Reduce returns p resampled to w × h, no larger than it: each pixel
// the mean of the area it covers.
func (p *Pixmap) Reduce(w, h int) *Pixmap {
	n := p.N
	out := &Pixmap{W: w, H: h, N: n, Pix: make([]byte, w*h*n)}
	xs, ys := spans(p.W, w), spans(p.H, h)
	row := make([]float32, w*n) // a source row reduced
	sum := make([]float32, w*n) // of the rows of an output row
	last := -1
	for y, sy := range ys {
		clear(sum)
		for j := sy.i0; j < sy.i1; j++ {
			if j != last {
				reduceRow(row, p.Pix[j*p.W*n:(j+1)*p.W*n], xs, n)
				last = j
			}
			f := sy.weight(j)
			for i, v := range row {
				sum[i] += f * v
			}
		}
		for i, v := range sum {
			out.Pix[y*w*n+i] = byte(min(v+0.5, 255))
		}
	}
	return out
}

func reduceRow(dst []float32, src []byte, xs []span, n int) {
	for x, sx := range xs {
		for c := range n {
			var v float32
			for i := sx.i0; i < sx.i1; i++ {
				v += sx.weight(i) * float32(src[i*n+c])
			}
			dst[x*n+c] = v
		}
	}
}

// span is the source pixels i0 to i1 an output pixel covers: the first
// and last in part.
type span struct {
	i0, i1            int
	first, mid, final float32 // weights, adding up to 1
}

func (s *span) weight(i int) float32 {
	switch i {
	case s.i0:
		return s.first
	case s.i1 - 1:
		return s.final
	}
	return s.mid
}

// spans divides n source pixels among m ≤ n output pixels.
func spans(n, m int) []span {
	out := make([]span, m)
	for k := range out {
		// In units of 1/m of a source pixel.
		a, b := k*n, (k+1)*n
		s := span{i0: a / m, i1: (b + m - 1) / m, mid: float32(m) / float32(n)}
		s.first = float32((s.i0+1)*m-a) / float32(n)
		s.final = float32(b-(s.i1-1)*m) / float32(n)
		if s.i1-s.i0 == 1 {
			s.first, s.final = 1, 1
		}
		out[k] = s
	}
	return out
}
