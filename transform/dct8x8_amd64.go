//go:build amd64 && !purego

package transform

import "unsafe"

// IDCT8x8_ASM is retained as the named fallback for dispatch and tests. The
// former scalar-register assembly body was retired: on amd64 the SSE2 packed
// path (idct8Packed) is preferred before this branch is reached, and the arm64
// NEON implementation lives in dct_arm64.go. Routing to the scalar oracle keeps
// TestIDCT8x8_ASMvsScalar, TestIDCT8GuardPages and BenchmarkIDCT8x8_ASM valid
// without carrying unreachable assembly.
func IDCT8x8_ASM(block *int16) {
	if block == nil {
		return
	}
	IDCT8x8Scalar(unsafe.Slice(block, 64))
}

func DCT8x8_ASM(block *int16) {
	if block == nil {
		return
	}
	DCT8x8(unsafe.Slice(block, 64))
}
