package dataloader

import (
	"context"
	"sync"
	"time"
)

type LoaderConfig[K comparable, V any] struct {
	MaxBatch int
	Wait     time.Duration
	Fetch    func(context.Context, []K) (map[K]V, error)
}

type Loader[K comparable, V any] struct {
	config LoaderConfig[K, V]
	ctx    context.Context   // HTTP 요청 수명. 개별 Load의 취소와 분리한다.
	cache  map[K]*request[V] // 완료 결과와 실행 중인 조회를 함께 공유한다.
	batch  *batch[K, V]
	mu     sync.Mutex
}

type batch[K comparable, V any] struct {
	requests map[K]*request[V]
}

type request[V any] struct {
	result V
	err    error
	done   chan struct{}
}

func NewLoader[K comparable, V any](ctx context.Context, cfg LoaderConfig[K, V]) *Loader[K, V] {
	if cfg.MaxBatch < 1 || cfg.Wait < 0 || cfg.Fetch == nil {
		panic("invalid loader config")
	}
	return &Loader[K, V]{
		ctx: ctx, config: cfg, cache: make(map[K]*request[V]),
	}
}

func (l *Loader[K, V]) Load(ctx context.Context, key K) (V, error) {
	var zero V
	if err := ctx.Err(); err != nil {
		return zero, err
	}
	if err := l.ctx.Err(); err != nil {
		return zero, err
	}

	l.mu.Lock()
	req, exists := l.cache[key]
	if !exists {
		req = &request[V]{done: make(chan struct{})}
		l.cache[key] = req
		if l.batch == nil {
			l.batch = &batch[K, V]{requests: make(map[K]*request[V])}
			b := l.batch
			time.AfterFunc(l.config.Wait, func() { l.dispatch(b) })
		}
		l.batch.requests[key] = req
	}
	b := l.batch
	shouldDispatch := b != nil && len(b.requests) >= l.config.MaxBatch
	l.mu.Unlock()

	if shouldDispatch {
		go l.dispatch(b)
	}

	select {
	case <-req.done:
		return req.result, req.err
	case <-ctx.Done():
		return zero, ctx.Err()
	case <-l.ctx.Done():
		return zero, l.ctx.Err()
	}
}

func (l *Loader[K, V]) dispatch(b *batch[K, V]) {
	l.mu.Lock()
	if l.batch != b {
		l.mu.Unlock()
		return
	}
	l.batch = nil
	keys := make([]K, 0, len(b.requests))
	for k := range b.requests {
		keys = append(keys, k)
	}
	l.mu.Unlock()

	results, err := l.config.Fetch(l.ctx, keys)

	l.mu.Lock()
	defer l.mu.Unlock()
	for key, req := range b.requests {
		req.result = results[key]
		req.err = err
		if err != nil {
			delete(l.cache, key)
		}
		close(req.done)
	}
}
