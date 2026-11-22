package cube

import (
	"sync"
)

type Atomic[T any] struct {
	lock sync.Mutex
	val  T
}

func (av *Atomic[T]) Load() T {
	av.lock.Lock()
	defer av.lock.Unlock()
	return av.val
}

func (av *Atomic[T]) Store(v T) {
	av.lock.Lock()
	defer av.lock.Unlock()

	av.val = v
}

func (av *Atomic[T]) Update[R any](fn func(ptr *T) R) R {
	av.lock.Lock()
	defer av.lock.Unlock()

	return fn(&av.val)
}
