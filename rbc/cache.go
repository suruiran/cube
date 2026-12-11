package rbc

import (
	"errors"
	"reflect"
	"sync"
)

var errComputePanicked = errors.New("cube.rbc: compute panicked")

type _cacheEntry struct {
	done chan struct{}
	val  any
	err  error
}

type _StaticCache struct {
	items sync.Map
}

func (gc *_StaticCache) GetOrCompute(key reflect.Type, compute func() (any, error)) (any, error) {
	if raw, ok := gc.items.Load(key); ok {
		entry := raw.(*_cacheEntry)
		<-entry.done
		return entry.val, entry.err
	}

	entry := &_cacheEntry{done: make(chan struct{})}
	if raw, loaded := gc.items.LoadOrStore(key, entry); loaded {
		existing := raw.(*_cacheEntry)
		<-existing.done
		return existing.val, existing.err
	}

	defer func() {
		if r := recover(); r != nil {
			entry.err = errComputePanicked
			gc.items.CompareAndDelete(key, entry)
			close(entry.done)
			panic(r)
		}
	}()

	val, err := compute()
	entry.val = val
	entry.err = err
	if err != nil {
		gc.items.CompareAndDelete(key, entry)
	}
	close(entry.done)
	return val, err
}
