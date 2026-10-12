package dataloader

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestLoader_BatchAndDedup(t *testing.T) {
	var fetchCount atomic.Int32
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	loader := NewLoader(ctx, LoaderConfig[int, string]{
		MaxBatch: 10,
		Wait:     time.Minute,
		Fetch: func(ctx context.Context, keys []int) (map[int]string, error) {
			fetchCount.Add(1)
			out := make(map[int]string, len(keys))
			for _, k := range keys {
				out[k] = fmt.Sprintf("v%d", k)
			}
			return out, nil
		},
	})

	var wg sync.WaitGroup
	for i := range 50 {
		wg.Add(1)
		go func(k int) {
			defer wg.Done()
			v, err := loader.Load(ctx, k%10)
			if err != nil || v != fmt.Sprintf("v%d", k%10) {
				t.Errorf("key=%d err=%v v=%q", k, err, v)
			}
		}(i)
	}
	wg.Wait()

	if got := fetchCount.Load(); got != 1 {
		t.Errorf("fetch should run once, got %d", got)
	}
}

func TestInFlightDedupAndCallerCancellation(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()
	entered, release := make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	l := NewLoader(ctx, LoaderConfig[int, string]{MaxBatch: 1, Wait: time.Millisecond, Fetch: func(ctx context.Context, keys []int) (map[int]string, error) {
		if calls.Add(1) == 1 {
			close(entered)
		}
		select {
		case <-release:
			return map[int]string{7: "value"}, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}})
	firstCtx, firstCancel := context.WithCancel(ctx)
	first := make(chan error, 1)
	go func() { _, err := l.Load(firstCtx, 7); first <- err }()
	<-entered
	firstCancel()
	if err := <-first; !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
	shortCtx, shortCancel := context.WithTimeout(ctx, 10*time.Millisecond)
	_, duplicateErr := l.Load(shortCtx, 7)
	shortCancel()
	if !errors.Is(duplicateErr, context.DeadlineExceeded) {
		t.Fatalf("in-flight wait: %v", duplicateErr)
	}
	if calls.Load() != 1 {
		t.Fatalf("in-flight duplicate fetch: %d", calls.Load())
	}
	done := make(chan error, 1)
	go func() {
		v, err := l.Load(ctx, 7)
		if err == nil && v != "value" {
			err = fmt.Errorf("value %q", v)
		}
		done <- err
	}()
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 1 {
		t.Fatalf("duplicate fetch %d", calls.Load())
	}
}

func TestErrorRetryAndTimerDispatch(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()
	var calls atomic.Int32
	expected := errors.New("fetch failed")
	l := NewLoader(ctx, LoaderConfig[int, int]{MaxBatch: 10, Wait: time.Millisecond, Fetch: func(context.Context, []int) (map[int]int, error) {
		if calls.Add(1) == 1 {
			return nil, expected
		}
		return map[int]int{1: 42}, nil
	}})
	if _, err := l.Load(ctx, 1); !errors.Is(err, expected) {
		t.Fatalf("first error %v", err)
	}
	if v, err := l.Load(ctx, 1); err != nil || v != 42 {
		t.Fatalf("retry %d %v", v, err)
	}
	if v, err := l.Load(ctx, 1); err != nil || v != 42 || calls.Load() != 2 {
		t.Fatalf("cache %d %v calls=%d", v, err, calls.Load())
	}
}

func TestRequestCancellationStopsFetch(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	entered, stopped := make(chan struct{}), make(chan struct{})
	l := NewLoader(ctx, LoaderConfig[int, int]{MaxBatch: 1, Wait: 0, Fetch: func(ctx context.Context, _ []int) (map[int]int, error) {
		close(entered)
		<-ctx.Done()
		close(stopped)
		return nil, ctx.Err()
	}})
	done := make(chan error, 1)
	go func() { _, err := l.Load(context.Background(), 1); done <- err }()
	<-entered
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("load blocked")
	}
	select {
	case <-stopped:
	case <-time.After(time.Second):
		t.Fatal("fetch blocked")
	}
}
