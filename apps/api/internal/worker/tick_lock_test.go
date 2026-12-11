package worker

import (
	"context"
	"math/rand/v2"
	"testing"
)

// A deploy runs the new container beside the old one until the old one
// stops: only the worker holding the lock ticks, and the other takes it over
// once the first lets go (ADR workers).
func TestTickLock_OneWorkerAtATime(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	key := rand.Int64() // not the production key: a dev server may hold that one

	old := &tickLock{pool: pool, key: key}
	next := &tickLock{pool: pool, key: key}
	defer next.release()

	held := func(l *tickLock) bool {
		t.Helper()
		ok, err := l.held(ctx)
		if err != nil {
			t.Fatalf("held: %v", err)
		}
		return ok
	}
	if !held(old) {
		t.Fatal("the first worker: want the lock")
	}
	if !held(old) {
		t.Fatal("the first worker, next tick: want the lock still held")
	}
	if held(next) {
		t.Fatal("a second worker while the first runs: want no lock")
	}
	old.release()
	if !held(next) {
		t.Fatal("the second worker once the first stopped: want the lock")
	}
}

func TestTickLock_NoPoolAlwaysTicks(t *testing.T) {
	var l tickLock
	if ok, err := l.held(context.Background()); !ok || err != nil {
		t.Fatal("no pool (tests that run the worker alone): want it to tick")
	}
	l.release()
}
