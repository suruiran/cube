package cube

import (
	"log/slog"
	"reflect"
	"sync"
)

type TypedPool[T any] struct {
	pool  sync.Pool
	reset func(T) error
}

func NewTypedPoolWithReset[T any](constructor func() T, reset func(val T) error) *TypedPool[T] {
	t := reflect.TypeFor[T]()
	switch t.Kind() {
	case reflect.Pointer, reflect.Map, reflect.Slice:
		{
			break
		}
	default:
		{
			slog.Warn(
				"cube.typedpool: non-pointer type causes heap allocation on Put; use a pointer type instead",
				"type", t,
			)
		}
	}
	return &TypedPool[T]{
		pool: sync.Pool{
			New: func() any {
				return constructor()
			},
		},
		reset: reset,
	}
}

func NewTypedPool[T any](constructor func() T) *TypedPool[T] {
	return NewTypedPoolWithReset(constructor, nil)
}

func (tp *TypedPool[T]) Get() T {
	return tp.pool.Get().(T)
}

func (tp *TypedPool[T]) Put(v T) {
	if tp.reset != nil {
		if err := tp.reset(v); err != nil {
			return
		}
	}
	tp.pool.Put(v)
}
