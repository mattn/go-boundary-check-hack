package hexdecode

import (
	"encoding/hex"
	"fmt"
	"testing"
)

func makeSrc(n int) []byte {
	raw := make([]byte, n)
	for i := range raw {
		raw[i] = byte(i)
	}
	src := make([]byte, hex.EncodedLen(n))
	hex.Encode(src, raw)
	return src
}

func BenchmarkDecodeOld(b *testing.B) {
	for _, size := range []int{256, 1024, 4096, 16384} {
		src := makeSrc(size)
		dst := make([]byte, hex.DecodedLen(len(src)))
		b.Run(fmt.Sprintf("%d", size), func(b *testing.B) {
			b.SetBytes(int64(len(src)))
			for b.Loop() {
				DecodeOld(dst, src)
			}
		})
	}
}

func BenchmarkDecodeNew(b *testing.B) {
	for _, size := range []int{256, 1024, 4096, 16384} {
		src := makeSrc(size)
		dst := make([]byte, hex.DecodedLen(len(src)))
		b.Run(fmt.Sprintf("%d", size), func(b *testing.B) {
			b.SetBytes(int64(len(src)))
			for b.Loop() {
				DecodeNew(dst, src)
			}
		})
	}
}
