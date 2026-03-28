package hexdecode

// PairSumOld uses i, i+1 indexing with len(s) as the bound.
// The compiler cannot prove i+1 < len(s), so a bounds check remains on s[i+1].
func PairSumOld(s []int64) int64 {
	var sum int64
	for i := 0; i < len(s); i += 2 {
		sum += s[i] + s[i+1]
	}
	return sum
}

// PairSumNew uses len(s)-1 as the bound.
// The compiler can prove both s[i] and s[i+1] are in bounds.
func PairSumNew(s []int64) int64 {
	var sum int64
	for i := 0; i < len(s)-1; i += 2 {
		sum += s[i] + s[i+1]
	}
	return sum
}

// PairSumHint uses an explicit bounds hint (_ = s[i+1]) to
// let the compiler eliminate the check on s[i].
func PairSumHint(s []int64) int64 {
	var sum int64
	for i := 0; i < len(s); i += 2 {
		_ = s[i+1] // BCE hint
		sum += s[i] + s[i+1]
	}
	return sum
}

// PairSumSlice reslices to a 2-element window.
// The single bounds check on the reslice covers both accesses.
func PairSumSlice(s []int64) int64 {
	var sum int64
	for i := 0; i < len(s)-1; i += 2 {
		p := s[i : i+2 : i+2]
		sum += p[0] + p[1]
	}
	return sum
}
