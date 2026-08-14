package rand

import "testing"

func BenchmarkPool(b *testing.B) {
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_ = randIntViaPool()
		}
	})
}

func randIntViaPool() int {
	rand := GetRand()
	defer PutRand(rand)
	return rand.Int()
}
