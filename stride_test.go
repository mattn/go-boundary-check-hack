package hexdecode

import (
	"fmt"
	"testing"
)

func makeInts(n int) []int64 {
	s := make([]int64, n)
	for i := range s {
		s[i] = int64(i)
	}
	return s
}

func BenchmarkPairSumOld(b *testing.B) {
	for _, size := range []int{256, 1024, 4096, 16384} {
		s := makeInts(size)
		b.Run(fmt.Sprintf("%d", size), func(b *testing.B) {
			for b.Loop() {
				PairSumOld(s)
			}
		})
	}
}

func BenchmarkPairSumNew(b *testing.B) {
	for _, size := range []int{256, 1024, 4096, 16384} {
		s := makeInts(size)
		b.Run(fmt.Sprintf("%d", size), func(b *testing.B) {
			for b.Loop() {
				PairSumNew(s)
			}
		})
	}
}

func BenchmarkPairSumHint(b *testing.B) {
	for _, size := range []int{256, 1024, 4096, 16384} {
		s := makeInts(size)
		b.Run(fmt.Sprintf("%d", size), func(b *testing.B) {
			for b.Loop() {
				PairSumHint(s)
			}
		})
	}
}

func BenchmarkPairSumSlice(b *testing.B) {
	for _, size := range []int{256, 1024, 4096, 16384} {
		s := makeInts(size)
		b.Run(fmt.Sprintf("%d", size), func(b *testing.B) {
			for b.Loop() {
				PairSumSlice(s)
			}
		})
	}
}
