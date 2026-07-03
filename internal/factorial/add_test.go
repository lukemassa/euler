package factorial

import "testing"

func BenchmarkNumTrailingZeros_NaiveGo(b *testing.B) {
	for i := range b.N {
		NumTrailingZeros_NaiveGo(uint64(i))
	}
}

func BenchmarkNumTrailingZeros_NaiveAssembly(b *testing.B) {
	for i := range b.N {
		NumTrailingZeros_NaiveAssembly(uint64(i))
	}
}

func BenchmarkNumTrailingZeros_SmartAssembly(b *testing.B) {
	for i := range b.N {
		NumTrailingZeros_SmartAssembly(uint64(i))
	}
}

func TestNumTrailingZeros(t *testing.T) {
	for i := range uint64(100) {
		naiveGo := NumTrailingZeros_NaiveGo(i)
		naiveAssembly := NumTrailingZeros_NaiveAssembly(i)
		smartAssembly := NumTrailingZeros_SmartAssembly(i)

		if naiveGo != naiveAssembly {
			t.Errorf("Naive go got %d, but naive assembly got %d", naiveGo, naiveAssembly)
		}

		if naiveGo != smartAssembly {
			t.Errorf("Naive go got %d, but smart assembly got %d", naiveGo, smartAssembly)
		}
	}
}
