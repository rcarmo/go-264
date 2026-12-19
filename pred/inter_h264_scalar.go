package pred

// interPredLumaH264Scalar preserves sequential source reads and output writes
// when library callers overlap the two buffers. It also serves as the simple
// scalar reference for architecture-specific interpolation tests.
//
// Intermediate reads whose values never reach the output (for example the
// horizontal half-pel term at fy==2, which the mcXY switch discards) are
// omitted: clampRef is pure, so dropping a dead read cannot change the result
// even when out and ref alias. Every read that does feed the output keeps its
// original position relative to the other reads and to the output write.
func interPredLumaH264Scalar(out []uint8, outStride int, ref []uint8, refStride int, baseX, baseY, w, h int, mv MotionVector) {
	if w <= 0 || h <= 0 || outStride < w || len(out) < w || h-1 > (len(out)-w)/outStride || refStride <= 0 || len(ref) == 0 {
		return
	}
	refH := len(ref) / refStride
	mvx, mvy := int(mv.X), int(mv.Y)
	ix, iy := mvx>>2, mvy>>2
	fx, fy := mvx&3, mvy&3

	if fx == 0 && fy == 0 {
		// Integer pel
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				out[y*outStride+x] = clampRef(ref, refStride, baseX+ix+x, baseY+iy+y, refH)
			}
		}
		return
	}

	if fy == 0 {
		// Horizontal half/quarter pel only
		for y := 0; y < h; y++ {
			ry := baseY + iy + y
			for x := 0; x < w; x++ {
				rx := baseX + ix + x
				if fx == 2 {
					// Half pel horizontal: 6-tap
					v := h264Tap6(
						int(clampRef(ref, refStride, rx-2, ry, refH)),
						int(clampRef(ref, refStride, rx-1, ry, refH)),
						int(clampRef(ref, refStride, rx, ry, refH)),
						int(clampRef(ref, refStride, rx+1, ry, refH)),
						int(clampRef(ref, refStride, rx+2, ry, refH)),
						int(clampRef(ref, refStride, rx+3, ry, refH)))
					out[y*outStride+x] = clip8i((v + 16) >> 5)
				} else {
					// Quarter pel: average of integer and half
					half := h264Tap6(
						int(clampRef(ref, refStride, rx-2, ry, refH)),
						int(clampRef(ref, refStride, rx-1, ry, refH)),
						int(clampRef(ref, refStride, rx, ry, refH)),
						int(clampRef(ref, refStride, rx+1, ry, refH)),
						int(clampRef(ref, refStride, rx+2, ry, refH)),
						int(clampRef(ref, refStride, rx+3, ry, refH)))
					halfPel := clip8i((half + 16) >> 5)
					var intPel uint8
					if fx == 1 {
						intPel = clampRef(ref, refStride, rx, ry, refH)
					} else {
						intPel = clampRef(ref, refStride, rx+1, ry, refH)
					}
					out[y*outStride+x] = uint8((int(intPel) + int(halfPel) + 1) >> 1)
				}
			}
		}
		return
	}

	if fx == 0 {
		// Vertical half/quarter pel only
		for y := 0; y < h; y++ {
			ry := baseY + iy + y
			for x := 0; x < w; x++ {
				rx := baseX + ix + x
				if fy == 2 {
					v := h264Tap6(
						int(clampRef(ref, refStride, rx, ry-2, refH)),
						int(clampRef(ref, refStride, rx, ry-1, refH)),
						int(clampRef(ref, refStride, rx, ry, refH)),
						int(clampRef(ref, refStride, rx, ry+1, refH)),
						int(clampRef(ref, refStride, rx, ry+2, refH)),
						int(clampRef(ref, refStride, rx, ry+3, refH)))
					out[y*outStride+x] = clip8i((v + 16) >> 5)
				} else {
					half := h264Tap6(
						int(clampRef(ref, refStride, rx, ry-2, refH)),
						int(clampRef(ref, refStride, rx, ry-1, refH)),
						int(clampRef(ref, refStride, rx, ry, refH)),
						int(clampRef(ref, refStride, rx, ry+1, refH)),
						int(clampRef(ref, refStride, rx, ry+2, refH)),
						int(clampRef(ref, refStride, rx, ry+3, refH)))
					halfPel := clip8i((half + 16) >> 5)
					var intPel uint8
					if fy == 1 {
						intPel = clampRef(ref, refStride, rx, ry, refH)
					} else {
						intPel = clampRef(ref, refStride, rx, ry+1, refH)
					}
					out[y*outStride+x] = uint8((int(intPel) + int(halfPel) + 1) >> 1)
				}
			}
		}
		return
	}

	// Both fx and fy non-zero: diagonal
	// First compute horizontal half-pel at fy positions, then vertical 6-tap on that
	if fx == 2 && fy == 2 {
		// Full half-pel diagonal: H then V on the H result
		// Intermediate: horizontal 6-tap for rows [ry-2..ry+3+h]
		tmpH := make([]int, (h+5)*w)
		for y := -2; y < h+3; y++ {
			ry := baseY + iy + y
			for x := 0; x < w; x++ {
				rx := baseX + ix + x
				tmpH[(y+2)*w+x] = h264Tap6(
					int(clampRef(ref, refStride, rx-2, ry, refH)),
					int(clampRef(ref, refStride, rx-1, ry, refH)),
					int(clampRef(ref, refStride, rx, ry, refH)),
					int(clampRef(ref, refStride, rx+1, ry, refH)),
					int(clampRef(ref, refStride, rx+2, ry, refH)),
					int(clampRef(ref, refStride, rx+3, ry, refH)))
			}
		}
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				v := h264Tap6(tmpH[y*w+x], tmpH[(y+1)*w+x], tmpH[(y+2)*w+x], tmpH[(y+3)*w+x], tmpH[(y+4)*w+x], tmpH[(y+5)*w+x])
				out[y*outStride+x] = clip8i((v + 512) >> 10)
			}
		}
		return
	}

	// Quarter-pel diagonal positions follow FFmpeg's h264_qpel mcXY table:
	// odd/odd positions average a horizontal and a vertical half-pel; positions
	// with one coordinate at half-pel average that directional half-pel with the
	// true diagonal half-pel (HV). Using only H/V halves for mc21/mc12/etc. makes
	// P/B inter prediction visibly drift even when CABAC and MVs are correct.
	//
	// Each mcXY case below computes only the terms it consumes. The former
	// code computed hHalf and vHalf unconditionally, then selected; the unused
	// term's reads were dead (clampRef is pure) and are skipped. Kept reads
	// retain their original order: for fx==2 the horizontal half-pel is read
	// before hvHalf; for fy==2 the vertical half-pel is read before hvHalf;
	// odd/odd reads horizontal then vertical. hvHalf itself still reads rows
	// ry-2..ry+3 in order, columns rx-2..rx+3 within each row.
	hvHalf := func(rx, ry int) uint8 {
		var tmp [6]int
		for yy := -2; yy <= 3; yy++ {
			ryy := ry + yy
			tmp[yy+2] = h264Tap6(
				int(clampRef(ref, refStride, rx-2, ryy, refH)),
				int(clampRef(ref, refStride, rx-1, ryy, refH)),
				int(clampRef(ref, refStride, rx, ryy, refH)),
				int(clampRef(ref, refStride, rx+1, ryy, refH)),
				int(clampRef(ref, refStride, rx+2, ryy, refH)),
				int(clampRef(ref, refStride, rx+3, ryy, refH)))
		}
		v := h264Tap6(tmp[0], tmp[1], tmp[2], tmp[3], tmp[4], tmp[5])
		return clip8i((v + 512) >> 10)
	}
	for y := 0; y < h; y++ {
		ry := baseY + iy + y
		for x := 0; x < w; x++ {
			rx := baseX + ix + x
			var a, b uint8
			switch {
			case fx == 2:
				hRow := ry
				if fy == 3 {
					hRow = ry + 1
				}
				a = clip8i((h264Tap6(
					int(clampRef(ref, refStride, rx-2, hRow, refH)),
					int(clampRef(ref, refStride, rx-1, hRow, refH)),
					int(clampRef(ref, refStride, rx, hRow, refH)),
					int(clampRef(ref, refStride, rx+1, hRow, refH)),
					int(clampRef(ref, refStride, rx+2, hRow, refH)),
					int(clampRef(ref, refStride, rx+3, hRow, refH))) + 16) >> 5)
				b = hvHalf(rx, ry)
			case fy == 2:
				vCol := rx
				if fx == 3 {
					vCol = rx + 1
				}
				a = clip8i((h264Tap6(
					int(clampRef(ref, refStride, vCol, ry-2, refH)),
					int(clampRef(ref, refStride, vCol, ry-1, refH)),
					int(clampRef(ref, refStride, vCol, ry, refH)),
					int(clampRef(ref, refStride, vCol, ry+1, refH)),
					int(clampRef(ref, refStride, vCol, ry+2, refH)),
					int(clampRef(ref, refStride, vCol, ry+3, refH))) + 16) >> 5)
				b = hvHalf(rx, ry)
			default:
				hRow := ry
				if fy == 3 {
					hRow = ry + 1
				}
				vCol := rx
				if fx == 3 {
					vCol = rx + 1
				}
				a = clip8i((h264Tap6(
					int(clampRef(ref, refStride, rx-2, hRow, refH)),
					int(clampRef(ref, refStride, rx-1, hRow, refH)),
					int(clampRef(ref, refStride, rx, hRow, refH)),
					int(clampRef(ref, refStride, rx+1, hRow, refH)),
					int(clampRef(ref, refStride, rx+2, hRow, refH)),
					int(clampRef(ref, refStride, rx+3, hRow, refH))) + 16) >> 5)
				b = clip8i((h264Tap6(
					int(clampRef(ref, refStride, vCol, ry-2, refH)),
					int(clampRef(ref, refStride, vCol, ry-1, refH)),
					int(clampRef(ref, refStride, vCol, ry, refH)),
					int(clampRef(ref, refStride, vCol, ry+1, refH)),
					int(clampRef(ref, refStride, vCol, ry+2, refH)),
					int(clampRef(ref, refStride, vCol, ry+3, refH))) + 16) >> 5)
			}
			out[y*outStride+x] = uint8((int(a) + int(b) + 1) >> 1)
		}
	}
}
