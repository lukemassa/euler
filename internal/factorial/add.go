package factorial

func NumTrailingZeros(x uint64) int

//go:noinline
func NumTrailingZeros2(x uint64) uint64 {
	count := uint64(0)
	for x > 0 {
		x /= 5
		count += x
	}
	return count
}
