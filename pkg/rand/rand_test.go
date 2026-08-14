package rand

import (
	"math/rand"
	"testing"
)

func BenchmarkLockedSource_Int63(b *testing.B) {
	source := NewLockSource()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			source.Int63()
		}
	})
}

func BenchmarkSource_Int63(b *testing.B) {
	b.Skip("skipped cause that will panic if your machine has more than 1 CPU core")
	source := rand.NewSource(rand.Int63())
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			source.Int63()
		}
	})
}
