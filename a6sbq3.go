package mathops

import "testing"

// Benchmark function for Square
func BenchmarkSquare(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Square(10)
	}
}
