package factorial

func NumTrailingZeros_NaiveAssembly(x uint64) uint64

//go:noinline
func NumTrailingZeros_NaiveGo(x uint64) uint64 {
	count := uint64(0)
	for x > 0 {
		x /= 5
		count += x
	}
	return count
}

func NumTrailingZeros_SmartAssembly(x uint64) uint64
