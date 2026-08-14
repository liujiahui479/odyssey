package rand

import (
	"math/rand"
	"sync"
)

var pool = sync.Pool{New: func() any {
	return rand.New(NewLockSource())
}}

func GetRand() *rand.Rand {
	return pool.Get().(*rand.Rand)
}

func PutRand(r *rand.Rand) {
	pool.Put(r)
}
