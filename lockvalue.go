package cube

import (
	"sync"
)

type LockValue[T any] struct {
	lock sync.Mutex
	val  T
}

func (lv *LockValue[T]) Load() T {
	lv.lock.Lock()
	defer lv.lock.Unlock()
	return lv.val
}

func (lv *LockValue[T]) Store(v T) {
	lv.lock.Lock()
	defer lv.lock.Unlock()

	lv.val = v
}

func (lv *LockValue[T]) Compute(fn func() T) {
	lv.Store(fn())
}

func (lv *LockValue[T]) Do[R any](fn func(ptr *T) R) R {
	lv.lock.Lock()
	defer lv.lock.Unlock()

	return fn(&lv.val)
}
